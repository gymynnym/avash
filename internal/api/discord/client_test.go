package discord

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestUpdateAvatar(t *testing.T) {
	client := NewClient("test")
	client.HTTPClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPatch || req.URL.String() != "https://discord.com/api/v10/users/@me" {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		if req.Header.Get("Authorization") != "Bot test-token" ||
			req.Header.Get("Content-Type") != "application/json" ||
			req.UserAgent() != "DiscordBot (https://github.com/gymynnym/avash, test)" {
			t.Fatal("unexpected Discord request headers")
		}
		var body map[string]string
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body) != 1 || body["avatar"] != "data:image/gif;base64,R0lG" {
			t.Fatalf("expected only the avatar data URI, got %v", body)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"bot":true,"avatar":"a_hash"}`)),
		}, nil
	})
	hash, err := client.UpdateAvatar(t.Context(), "test-token", "image/gif", []byte("GIF"))
	if err != nil || hash != "a_hash" {
		t.Fatalf("unexpected avatar hash %q, err=%v", hash, err)
	}
}

func TestUpdateAvatarErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		want   string
	}{
		{401, `{"message":"Unauthorized"}`, "HTTP 401"},
		{400, `{"code":50035,"message":"Invalid Form Body"}`, "code 50035"},
		{429, `{"retry_after":1.25}`, "retry after 1.25 seconds"},
		{429, `{}`, "retry after 3 seconds"},
		{502, "invalid response", "HTTP 502"},
		{200, "invalid response", "failed to decode"},
		{200, `{"avatar":null}`, "no avatar hash"},
	} {
		client := NewClient("test")
		client.HTTPClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: tc.status,
				Header:     http.Header{"Retry-After": []string{"3"}},
				Body:       io.NopCloser(strings.NewReader(tc.body)),
			}, nil
		})
		_, err := client.UpdateAvatar(t.Context(), "test-token", "image/png", []byte("png"))
		if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "test-token") {
			t.Errorf("status %d: expected %q without credentials, got %v", tc.status, tc.want, err)
		}
	}
}
