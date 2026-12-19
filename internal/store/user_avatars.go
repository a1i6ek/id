package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/id/internal/model"
)

// UserAvatar is a person's picture, or ErrNotFound for none. Never cached,
// as nothing of a user is.
func (s *Store) UserAvatar(ctx context.Context, userID uuid.UUID) (*model.UserAvatar, error) {
	var avatar model.UserAvatar
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&avatar).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &avatar, nil
}

// UserAvatarVersion is the version of a person's picture, "" for none:
// what their profile carries, without the bytes.
func (s *Store) UserAvatarVersion(ctx context.Context, userID uuid.UUID) (string, error) {
	var versions []string
	err := s.db.WithContext(ctx).Model(&model.UserAvatar{}).
		Where("user_id = ?", userID).Limit(1).Pluck("version", &versions).Error
	if err != nil || len(versions) == 0 {
		return "", err
	}
	return versions[0], nil
}

// SetUserAvatar puts a picture in place of the person's, in one statement.
func (s *Store) SetUserAvatar(ctx context.Context, avatar *model.UserAvatar) error {
	return translate(s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"content_type", "data", "version", "updated_at"}),
	}).Create(avatar).Error)
}

// AddUserAvatar gives a picture only to a person who has none: a provider's
// never replaces one they chose.
func (s *Store) AddUserAvatar(ctx context.Context, avatar *model.UserAvatar) error {
	return translate(s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoNothing: true,
	}).Create(avatar).Error)
}

// RemoveUserAvatar removes a person's picture, and says whether they had one.
func (s *Store) RemoveUserAvatar(ctx context.Context, userID uuid.UUID) (bool, error) {
	result := s.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&model.UserAvatar{})
	return result.RowsAffected > 0, translate(result.Error)
}
