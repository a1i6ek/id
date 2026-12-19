package federation

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/a1i6ek/id/internal/model"
)

// pictureTimeout bounds what fetching a new account's picture adds to its
// sign-in: past it the account is made without one.
const pictureTimeout = 5 * time.Second

var errPictureStatus = errors.New("the provider did not send the picture")

// takePicture gives a new account the picture its provider sent, where it
// has none. It never holds up the sign-in: a picture that cannot be fetched
// or is not a PNG or JPEG is left out, and logged.
func (s *Service) takePicture(ctx context.Context, user *model.User, provider *model.SocialProvider, address string) {
	if address == "" {
		return
	}

	data, err := fetchPicture(ctx, s.social, address)
	if err != nil {
		s.log.Warn("a social provider's picture could not be fetched", "provider", provider.Slug, "error", err)
		return
	}

	avatar, err := model.NewUserAvatar(user.ID, data)
	if err != nil {
		s.log.Warn("a social provider's picture was not taken", "provider", provider.Slug, "error", err)
		return
	}

	if err := s.store.AddUserAvatar(ctx, &avatar); err != nil {
		s.log.Error("saving a social provider's picture failed", "provider", provider.Slug, "error", err)
	}
}

// fetchPicture reads a picture from a provider through client, which must
// be the guarded one (outbound.NewFederationClient), reading no more than a
// picture may be, so a provider cannot make it read without end.
func fetchPicture(ctx context.Context, client *http.Client, address string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, pictureTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	// Only what is kept: a provider that can send WebP or AVIF sends one of these instead.
	request.Header.Set("Accept", "image/png, image/jpeg")

	answer, err := client.Do(request)
	if urlError, ok := errors.AsType[*url.Error](err); ok {
		// Its address, which carries the provider's signed query, is never logged.
		return nil, urlError.Err
	}
	if err != nil {
		return nil, err
	}
	defer answer.Body.Close()

	if answer.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", errPictureStatus, answer.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(answer.Body, model.LogoMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > model.LogoMaxBytes {
		return nil, model.ErrLogoTooLarge
	}
	return data, nil
}
