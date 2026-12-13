package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/id/internal/model"
)

func (s *Store) CreateAppChallenge(ctx context.Context, challenge *model.AppChallenge) error {
	return translate(s.db.WithContext(ctx).Create(challenge).Error)
}

// TakeAppChallenge spends an application's challenge, once, in one
// conditional UPDATE: ErrNotFound when it is not the application's, has
// expired, or was taken already.
func (s *Store) TakeAppChallenge(ctx context.Context, applicationID uuid.UUID, hash string, now time.Time) error {
	result := s.db.WithContext(ctx).Model(&model.AppChallenge{}).
		Where("hash = ? AND application_id = ? AND used_at IS NULL AND expires_at > ?", hash, applicationID, now).
		Update("used_at", now)
	if result.Error != nil {
		return translate(result.Error)
	}
	if result.RowsAffected != 1 {
		return ErrNotFound
	}
	return nil
}

// CreateAppAttestKey keeps a key Apple attested: ErrDuplicate when the
// application already has it, as each key is attested only once.
func (s *Store) CreateAppAttestKey(ctx context.Context, key *model.AppAttestKey) error {
	return translate(s.db.WithContext(ctx).Create(key).Error)
}

func (s *Store) AppAttestKey(ctx context.Context, applicationID uuid.UUID, keyID string) (*model.AppAttestKey, error) {
	var key model.AppAttestKey
	err := s.db.WithContext(ctx).First(&key, "application_id = ? AND key_id = ?", applicationID, keyID).Error
	if err != nil {
		return nil, translate(err)
	}
	return &key, nil
}

// AdvanceAppAttestKey moves a key's counter to an assertion's, in one
// conditional UPDATE that only raises it: ErrAlreadyUsed when another
// assertion got there first, so two requests never both pass on one count.
func (s *Store) AdvanceAppAttestKey(ctx context.Context, key *model.AppAttestKey, counter int64, expiresAt time.Time) error {
	result := s.db.WithContext(ctx).Model(&model.AppAttestKey{}).
		Where("id = ? AND counter < ?", key.ID, counter).
		Updates(map[string]any{"counter": counter, "expires_at": expiresAt})
	if result.Error != nil {
		return translate(result.Error)
	}
	if result.RowsAffected != 1 {
		return ErrAlreadyUsed
	}
	return nil
}
