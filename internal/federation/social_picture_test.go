package federation

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a1i6ek/id/internal/model"
)

func pictureBytes(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewRGBA(image.Rect(0, 0, 64, 64))); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// What a provider sends is read only as far as a picture may go, and only
// from an answer that is one.
func TestFetchPictureReadsOnlyAPicture(t *testing.T) {
	picture := pictureBytes(t)

	tests := []struct {
		name   string
		answer func(http.ResponseWriter)
		want   error
	}{
		{name: "a picture", answer: func(w http.ResponseWriter) { _, _ = w.Write(picture) }},
		{name: "an error page", answer: func(w http.ResponseWriter) { w.WriteHeader(http.StatusNotFound) }, want: errPictureStatus},
		{
			name:   "an answer without end",
			answer: func(w http.ResponseWriter) { _, _ = w.Write(make([]byte, model.LogoMaxBytes+10)) },
			want:   model.ErrLogoTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if accept := r.Header.Get("Accept"); !strings.Contains(accept, "image/png") {
					t.Errorf("Accept = %q, want the kept types", accept)
				}
				tt.answer(w)
			}))
			defer server.Close()

			data, err := fetchPicture(context.Background(), server.Client(), server.URL+"/photo.png?sign=secret")
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if err == nil && !bytes.Equal(data, picture) {
				t.Error("the picture read is not the one sent")
			}
		})
	}
}

// A failed fetch never names the address: a provider's carries a signed query.
func TestFetchPictureNeverReportsTheAddress(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	server.Close()

	_, err := fetchPicture(context.Background(), server.Client(), server.URL+"/photo.png?sign=secret")
	if err == nil || strings.Contains(err.Error(), "sign=secret") || strings.Contains(err.Error(), "photo.png") {
		t.Errorf("error = %v, want one without the address", err)
	}
}

// Only an https address with a host is a picture: a provider's own
// stand-in for none is left out where its kind says so.
func TestReadIdentityTakesThePicture(t *testing.T) {
	vk, _ := model.SocialSpecFor(model.SocialVK)
	google, _ := model.SocialSpecFor(model.SocialGoogle)

	tests := []struct {
		name   string
		spec   model.SocialSpec
		claims map[string]any
		want   string
	}{
		{name: "Google's picture", spec: google, claims: map[string]any{"sub": "1", "picture": "https://lh3.example/a"}, want: "https://lh3.example/a"},
		{name: "a picture over http", spec: google, claims: map[string]any{"sub": "1", "picture": "http://lh3.example/a"}},
		{name: "a picture that is not an address", spec: google, claims: map[string]any{"sub": "1", "picture": "javascript:alert(1)"}},
		{name: "an address with a password", spec: google, claims: map[string]any{"sub": "1", "picture": "https://me:pw@lh3.example/a"}},
		{
			name:   "VK's photo",
			spec:   vk,
			claims: map[string]any{"response": []any{map[string]any{"id": 1.0, "photo_200": "https://sun.example/p.jpg", "has_photo": 1.0}}},
			want:   "https://sun.example/p.jpg",
		},
		{
			name:   "VK's stand-in for no photo",
			spec:   vk,
			claims: map[string]any{"response": []any{map[string]any{"id": 1.0, "photo_200": "https://vk.example/camera_200.png", "has_photo": 0.0}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := readIdentity(tt.spec, tt.claims, nil).Picture; got != tt.want {
				t.Errorf("Picture = %q, want %q", got, tt.want)
			}
		})
	}
}
