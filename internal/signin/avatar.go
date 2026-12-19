package signin

import (
	"context"
	"errors"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/store"
)

// Avatar is the signed-in person's picture, or nil for none.
func (s *Service) Avatar(ctx context.Context, session *Session) (*model.UserAvatar, error) {
	avatar, err := s.store.UserAvatar(ctx, session.User.ID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	return avatar, err
}

// AvatarVersion is the version of the signed-in person's picture, "" for none.
func (s *Service) AvatarVersion(ctx context.Context, session *Session) (string, error) {
	return s.store.UserAvatarVersion(ctx, session.User.ID)
}

// SetAvatar puts a checked picture in place of the person's own.
func (s *Service) SetAvatar(ctx context.Context, session *Session, avatar model.UserAvatar, client authreq.Client) error {
	user := session.User
	avatar.UserID = user.ID

	if err := s.store.SetUserAvatar(ctx, &avatar); err != nil {
		return err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.profile_updated", client, map[string]any{"fields": []string{"avatar"}})
	return nil
}

// RemoveAvatar takes the person's picture away: they are shown by their
// initials again.
func (s *Service) RemoveAvatar(ctx context.Context, session *Session, client authreq.Client) error {
	user := session.User

	removed, err := s.store.RemoveUserAvatar(ctx, user.ID)
	if err != nil {
		return err
	}

	if removed {
		s.authreq.Record(ctx, user, user.Identifier(), "user.profile_updated", client, map[string]any{"fields": []string{"avatar"}})
	}
	return nil
}
