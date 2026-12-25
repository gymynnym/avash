package gravatar

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestGravatarAPIClient(t *testing.T) {
	const token = "test-token"
	const emailHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	client := &Client{
		APIBaseURL:   "https://api.gravatar.test/v3",
		OAuthBaseURL: "https://oauth.gravatar.test/oauth2",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/oauth2/token" {
					if err := r.ParseForm(); err != nil {
						t.Fatal(err)
					}
					if r.Form.Get("grant_type") != "authorization_code" || r.Form.Get("code") != "auth-code" {
						t.Errorf("unexpected token form: %v", r.Form)
					}
					return jsonResponse(http.StatusOK, `{"access_token":"issued-token","token_type":"bearer","scope":"auth gravatar-profile:manage"}`), nil
				}

				if got := r.Header.Get("Authorization"); got != "Bearer "+token {
					t.Errorf("unexpected auth header: %q", got)
				}

				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/v3/me/avatars":
					if r.URL.Query().Get("selected_email_hash") != emailHash {
						t.Errorf("missing selected_email_hash query")
					}
					return jsonResponse(http.StatusOK, `[{"image_id":"img-1","alt_text":"avash:weather/rain:1234567890ab","selected":true}]`), nil
				case r.Method == http.MethodPost && r.URL.Path == "/v3/me/avatars":
					if r.URL.Query().Get("select_avatar") != "true" {
						t.Errorf("expected select_avatar=true")
					}
					file, header, err := r.FormFile("image")
					if err != nil {
						t.Fatalf("missing multipart image field: %v", err)
					}
					defer func() { _ = file.Close() }()
					if ct := header.Header.Get("Content-Type"); ct != "image/png" {
						t.Errorf("expected image/png part Content-Type, got %q", ct)
					}
					content, _ := io.ReadAll(file)
					if header.Filename != "rain.png" || string(content) != "png-bytes" {
						t.Errorf("unexpected uploaded file: %s (%q)", header.Filename, string(content))
					}
					return jsonResponse(http.StatusOK, `{"image_id":"img-2","selected":true}`), nil
				case r.Method == http.MethodPost && r.URL.Path == "/v3/me/avatars/img-1/email":
					var body map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Fatal(err)
					}
					if body["email_hash"] != emailHash {
						t.Errorf("unexpected email_hash payload: %v", body)
					}
					return jsonResponse(http.StatusOK, `{}`), nil
				case r.Method == http.MethodPatch && r.URL.Path == "/v3/me/avatars/img-2":
					var body map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Fatal(err)
					}
					if body["alt_text"] != "avash:weather/rain:abcdef" {
						t.Errorf("unexpected alt_text payload: %v", body)
					}
					return jsonResponse(http.StatusOK, `{}`), nil
				default:
					return jsonResponse(http.StatusNotFound, `{"error":"not found"}`), nil
				}
			}),
		},
	}

	ctx := context.Background()
	avatars, err := client.ListAvatars(ctx, token, emailHash)
	if err != nil || len(avatars) != 1 || !avatars[0].Selected {
		t.Fatalf("ListAvatars failed: %+v, %v", avatars, err)
	}

	uploaded, err := client.UploadAvatar(ctx, token, emailHash, "rain.png", []byte("png-bytes"), true)
	if err != nil || uploaded.ImageID != "img-2" {
		t.Fatalf("UploadAvatar failed: %+v, %v", uploaded, err)
	}

	if err := client.SelectAvatar(ctx, token, "img-1", emailHash); err != nil {
		t.Fatalf("SelectAvatar failed: %v", err)
	}

	if err := client.UpdateAvatarMetadata(ctx, token, "img-2", "avash:weather/rain:abcdef"); err != nil {
		t.Fatalf("UpdateAvatarMetadata failed: %v", err)
	}

	authURL := client.AuthorizeURL("cid", "http://127.0.0.1:8787/callback", "xyz")
	if !strings.Contains(authURL, "client_id=cid") || !strings.Contains(authURL, "state=xyz") ||
		!strings.Contains(authURL, "scope%5B1%5D=auth") ||
		!strings.Contains(authURL, "scope%5B2%5D=gravatar-profile%3Aread") ||
		!strings.Contains(authURL, "scope%5B3%5D=gravatar-profile%3Amanage") {
		t.Fatalf("unexpected AuthorizeURL: %s", authURL)
	}

	tok, err := client.ExchangeCode(ctx, "cid", "secret", "http://127.0.0.1:8787/callback", "auth-code")
	if err != nil || tok.AccessToken != "issued-token" {
		t.Fatalf("ExchangeCode failed: %+v, %v", tok, err)
	}
}
