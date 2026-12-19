package integration

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"io"
	"net/http"
	"testing"
)

// A person's picture is theirs to set and remove through the My API, held
// to a PNG or JPEG by its bytes, and served back only with their token.
func TestLiveAPersonSetsAndRemovesTheirPicture(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	b := f.s.browser()
	if status := b.account(http.MethodPost, "/login", map[string]string{"email": adaEmail, "password": adaPassword}, nil); status != http.StatusOK {
		t.Fatalf("sign-in = %d", status)
	}
	token := b.myToken()
	my := f.s.my + "/api/v1/my"

	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 64, 64))); err != nil {
		t.Fatal(err)
	}

	if status, body := f.bearer(http.MethodGet, my+"/me", token, nil); status != http.StatusOK || body["user"].(map[string]any)["avatar"] != "" {
		t.Fatalf("a new account's avatar = %d %v, want none", status, body)
	}

	// A page called a picture is refused by what it is.
	page := base64.StdEncoding.EncodeToString([]byte("<!doctype html><script>alert(1)</script>"))
	if status, body := f.bearer(http.MethodPut, my+"/avatar", token, map[string]string{"data": page}); status != http.StatusUnsupportedMediaType || body["code"] != "avatar_type" {
		t.Errorf("uploading a page = %d %v, want 415 avatar_type", status, body)
	}

	status, body := f.bearer(http.MethodPut, my+"/avatar", token, map[string]string{"data": base64.StdEncoding.EncodeToString(picture.Bytes())})
	version, _ := body["user"].(map[string]any)["avatar"].(string)
	if status != http.StatusOK || len(version) != 16 {
		t.Fatalf("uploading a picture = %d %v, want 200 and its version", status, body)
	}

	request, _ := http.NewRequest(http.MethodGet, my+"/avatar?v="+version, nil)
	request.Header.Set("Authorization", "Bearer "+token)
	answer, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	served, _ := io.ReadAll(answer.Body)
	answer.Body.Close()
	if answer.StatusCode != http.StatusOK || answer.Header.Get("Content-Type") != "image/png" || !bytes.Equal(served, picture.Bytes()) {
		t.Errorf("the picture = %d %s, want the PNG uploaded", answer.StatusCode, answer.Header.Get("Content-Type"))
	}
	if cache := answer.Header.Get("Cache-Control"); cache != "private, max-age=31536000, immutable" {
		t.Errorf("the picture's Cache-Control = %q, want private", cache)
	}

	if status, _ := f.bearer(http.MethodGet, my+"/avatar", "not-a-token", nil); status != http.StatusUnauthorized {
		t.Errorf("the picture without a token = %d, want 401", status)
	}

	if status, body := f.bearer(http.MethodDelete, my+"/avatar", token, nil); status != http.StatusOK || body["user"].(map[string]any)["avatar"] != "" {
		t.Errorf("removing the picture = %d %v, want none left", status, body)
	}
	if status, body := f.bearer(http.MethodGet, my+"/avatar", token, nil); status != http.StatusNotFound || body["code"] != "avatar_not_found" {
		t.Errorf("the removed picture = %d %v, want 404 avatar_not_found", status, body)
	}
}
