package slack

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestClientSetPhoto(t *testing.T) {
	t.Run("uploads multipart image and parses avatar_hash", func(t *testing.T) {
		client := &Client{
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Method != http.MethodPost || req.URL.String() != "https://slack.com/api/users.setPhoto" {
						t.Fatalf("unexpected request: %s %s", req.Method, req.URL.String())
					}
					if req.Header.Get("Authorization") != "Bearer slack-user-token" {
						t.Fatalf("unexpected authorization header: %q", req.Header.Get("Authorization"))
					}
					mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
					if err != nil || mediaType != "multipart/form-data" {
						t.Fatalf("expected multipart/form-data, got %q (err=%v)", req.Header.Get("Content-Type"), err)
					}

					reader := multipart.NewReader(req.Body, params["boundary"])
					part, err := reader.NextPart()
					if err != nil {
						t.Fatalf("failed to read multipart part: %v", err)
					}
					if part.FormName() != "image" || part.FileName() != "avatar.png" {
						t.Fatalf("unexpected form part: name=%q filename=%q", part.FormName(), part.FileName())
					}
					if part.Header.Get("Content-Type") != "image/png" {
						t.Fatalf("expected image/png part content type, got %q", part.Header.Get("Content-Type"))
					}
					data, err := io.ReadAll(part)
					if err != nil || string(data) != "png-bytes" {
						t.Fatalf("unexpected part body: %q (err=%v)", string(data), err)
					}
					if _, err := reader.NextPart(); err != io.EOF {
						t.Fatalf("expected single multipart part, got err=%v", err)
					}

					return jsonResponse(http.StatusOK, `{
						"ok": true,
						"profile": {
							"avatar_hash": "76dabddc02c1",
							"image_512": "https://avatars.slack-edge.com/example_512.png"
						}
					}`), nil
				}),
			},
		}

		profile, err := client.SetPhoto(context.Background(), "slack-user-token", "avatar.png", "image/png", []byte("png-bytes"))
		if err != nil {
			t.Fatalf("SetPhoto failed: %v", err)
		}
		if profile == nil || profile.AvatarHash != "76dabddc02c1" {
			t.Fatalf("unexpected profile response: %+v", profile)
		}
	})

	t.Run("returns descriptive error when Slack responds ok=false", func(t *testing.T) {
		client := &Client{
			APIBaseURL: "https://slack.example/api/",
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.URL.String() != "https://slack.example/api/users.setPhoto" {
						t.Fatalf("unexpected custom base URL: %s", req.URL.String())
					}
					return jsonResponse(http.StatusOK, `{
						"ok": false,
						"error": "missing_scope",
						"needed": "users.profile:write",
						"provided": "identify"
					}`), nil
				}),
			},
		}

		_, err := client.SetPhoto(context.Background(), "slack-user-token", "avatar.png", "image/png", []byte("png-bytes"))
		if err == nil || !strings.Contains(err.Error(), "missing_scope") || !strings.Contains(err.Error(), "users.profile:write") {
			t.Fatalf("expected missing_scope error with needed scope, got %v", err)
		}
	})

	t.Run("returns error on non-200 HTTP status", func(t *testing.T) {
		client := &Client{
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return jsonResponse(http.StatusTooManyRequests, "rate limited"), nil
				}),
			},
		}

		_, err := client.SetPhoto(context.Background(), "slack-user-token", "avatar.png", "image/png", []byte("png-bytes"))
		if err == nil || !strings.Contains(err.Error(), "status 429") {
			t.Fatalf("expected status 429 error, got %v", err)
		}
	})
}
