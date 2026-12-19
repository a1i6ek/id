package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/id/internal/cache"
	"github.com/a1i6ek/id/internal/model"
)

// MyApplication is what the built-in my application follows from the
// configuration on every start: where the account app is, and its secret.
type MyApplication struct {
	// URL is the account app's origin (ID_MY_URL).
	URL string
	// Secret is the account app's client secret (ID_MY_CLIENT_SECRET); ""
	// leaves the one it has.
	Secret string
}

// EnsureSystemAPIs makes the server's own APIs and applications: the admin
// API with admin-cli, and the My API with the account app's application.
func (s *Store) EnsureSystemAPIs(ctx context.Context, my MyApplication) error {
	apis := map[string]*model.API{}

	for _, want := range model.SystemAPIs() {
		api, err := s.ensureSystemAPI(ctx, want)
		if err != nil {
			return err
		}
		apis[api.System] = api
	}

	if err := s.ensureAdminCLI(ctx, apis[model.SystemAdminAPI]); err != nil {
		return s.forgetting(ctx, err, cache.Grants)
	}
	return s.forgetting(ctx, s.ensureMyApplication(ctx, apis[model.SystemMyAPI], my), cache.Grants)
}

func (s *Store) ensureSystemAPI(ctx context.Context, want model.API) (*model.API, error) {
	var found model.API
	err := s.db.WithContext(ctx).Preload("Scopes").First(&found, "system = ?", want.System).Error
	if errors.Is(translate(err), ErrNotFound) {
		if err := s.CreateAPI(ctx, &want); err != nil {
			return nil, err
		}
		return &want, nil
	}
	if err != nil {
		return nil, err
	}

	existing := map[string]model.APIScope{}
	for _, scope := range found.Scopes {
		existing[scope.Name] = scope
	}

	scopes := make([]model.APIScope, 0, len(want.Scopes))
	for _, scope := range want.Scopes {
		if kept, ok := existing[scope.Name]; ok {
			scope.ID = kept.ID
		}
		scopes = append(scopes, scope)
	}

	if found.Identifier == want.Identifier && sameScopes(found.Scopes, scopes) {
		return &found, nil
	}

	found.Identifier = want.Identifier
	found.Scopes = scopes
	if err := s.SaveAPI(ctx, &found); err != nil {
		return nil, err
	}

	return &found, nil
}

func sameScopes(stored, wanted []model.APIScope) bool {
	if len(stored) != len(wanted) {
		return false
	}

	byID := map[uuid.UUID]model.APIScope{}
	for _, scope := range stored {
		byID[scope.ID] = scope
	}
	for _, scope := range wanted {
		have, ok := byID[scope.ID]
		if !ok || have.Name != scope.Name || have.Description != scope.Description || have.IsDefault != scope.IsDefault {
			return false
		}
	}
	return true
}

func (s *Store) ensureAdminCLI(ctx context.Context, admin *model.API) error {
	_, err := s.ApplicationByClientID(ctx, model.AdminCLIClientID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}

	app := &model.Application{
		Name:        model.AdminCLIClientID,
		Description: "Calls the admin API as a service. Give it admin API scopes, and the public key of the tool that uses it.",
		Profile:     model.ProfileMachine,
		// The admin API's own client stays in strict mode: it signs with a
		// key, and its tokens are bound to one (ADR 0012).
		TokenAuthMethod:          model.AuthPrivateKeyJWT,
		ClientID:                 model.AdminCLIClientID,
		IsEnabled:                true,
		AccessTokenLifetime:      5 * 60,
		IDTokenLifetime:          model.DefaultIDTokenLifetime,
		RefreshTokenLifetime:     model.DefaultRefreshTokenLifetime,
		RefreshTokenIdleLifetime: model.DefaultRefreshTokenIdleLifetime,
	}
	// It is made with no key: until an administrator registers the public
	// key of the tool that uses it, it cannot authenticate at all.
	app.Normalize()

	if err := s.CreateApplication(ctx, app); err != nil {
		return err
	}

	if err := s.AuthorizeApplicationAPI(ctx, app.ID, admin.ID, nil); err != nil {
		return err
	}

	s.forget(ctx, cache.Clients)
	return nil
}

// ensureMyApplication makes the account app's application, or brings it in
// line with the configuration: its redirects follow ID_MY_URL and its secret
// ID_MY_CLIENT_SECRET, so a deployment changes them in one place.
func (s *Store) ensureMyApplication(ctx context.Context, api *model.API, my MyApplication) error {
	now := time.Now()

	app, err := s.ApplicationByClientID(ctx, model.MyClientID)
	switch {
	case errors.Is(err, ErrNotFound):
		made := model.NewMyApplication(my.URL)
		if my.Secret != "" {
			made.UseSecret(my.Secret, now)
		}
		if err := s.CreateApplication(ctx, &made); err != nil {
			return err
		}
		app = &made
	case err != nil:
		return err
	default:
		changed := app.FollowMyURL(my.URL)
		if my.Secret != "" && app.UseSecret(my.Secret, now) {
			changed = true
		}
		if changed {
			if err := s.SaveApplication(ctx, app); err != nil {
				return err
			}
		}
	}
	s.forget(ctx, cache.Clients)

	// The account app does everything the My API offers, on every start:
	// taking a scope from it would only break the account pages.
	scopes := make([]uuid.UUID, 0, len(api.Scopes))
	for _, scope := range api.Scopes {
		scopes = append(scopes, scope.ID)
	}
	return s.AuthorizeApplicationAPI(ctx, app.ID, api.ID, scopes)
}
