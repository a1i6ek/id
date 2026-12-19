package model

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// An avatar is held to what a logo is: a page or an SVG named avatar.png
// would otherwise be served from the account's own origin.
func TestNewUserAvatarTakesOnlyPictures(t *testing.T) {
	owner := uuid.New()
	picture := pngOf(t, 96, 96)

	tests := []struct {
		name string
		data []byte
		want error
	}{
		{name: "a PNG", data: picture},
		{name: "an SVG", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), want: ErrLogoType},
		{name: "a page", data: []byte("<!doctype html><title>avatar.png</title>"), want: ErrLogoType},
		{name: "more than 512 KB", data: append(append([]byte{}, picture...), make([]byte, LogoMaxBytes)...), want: ErrLogoTooLarge},
		{name: "too small to see", data: pngOf(t, 8, 8), want: ErrLogoDimension},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			avatar, err := NewUserAvatar(owner, tt.data)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if err == nil && (avatar.UserID != owner || avatar.ContentType != "image/png" || len(avatar.Version) != 16) {
				t.Errorf("avatar = %v, %s, %q", avatar.UserID, avatar.ContentType, avatar.Version)
			}
		})
	}
}
