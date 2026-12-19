package model

import (
	"github.com/google/uuid"
)

// UserAvatar is a person's picture, one at most, which they upload on the
// account page or a social provider gave when it made the account. It is
// checked as a logo is (PNG or JPEG by its bytes, at most 512 KB) and kept
// here, never as an address: a picture is served from the account's own
// origin, and the browser asks no other site for it.
type UserAvatar struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	User   *User     `gorm:"constraint:OnDelete:CASCADE"`

	ContentType string `gorm:"size:32;not null;default:''"`

	// Data is only ever sent as the picture itself, never inside JSON.
	Data []byte `gorm:"not null"`

	// Version is a digest of Data, put in the picture's address so a browser
	// can keep it and still sees a new one at once.
	Version string `gorm:"size:16;not null;default:''"`
}

func (UserAvatar) TableName() string {
	return "user_avatars"
}

// NewUserAvatar checks an upload, or what a provider sent, by what it is.
func NewUserAvatar(userID uuid.UUID, data []byte) (UserAvatar, error) {
	contentType, version, err := checkPicture(data)
	if err != nil {
		return UserAvatar{}, err
	}

	return UserAvatar{UserID: userID, ContentType: contentType, Data: data, Version: version}, nil
}
