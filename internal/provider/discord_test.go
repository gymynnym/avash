package provider

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/gen2brain/avif"
)

func TestDiscordToken(t *testing.T) {
	p := NewDiscordProvider(nil)
	for _, token := range []string{"", "  ", "Bot test-token", "Bearer test-token", "bad\ntest-token"} {
		getenv := func(string) string { return token }
		if p.IsConfigured(getenv) != (strings.TrimSpace(token) != "") {
			t.Error("unexpected token detection")
		}
		err := p.ValidateEnv(getenv)
		if err == nil || !strings.Contains(err.Error(), EnvDiscordBotToken) || strings.Contains(err.Error(), "test-token") {
			t.Errorf("expected validation error without credentials, got %v", err)
		}
	}
}

func TestPrepareDiscordAvatar(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for _, tc := range []struct {
		format string
		encode func(*bytes.Buffer) error
	}{
		{"png", func(b *bytes.Buffer) error { return png.Encode(b, img) }},
		{"jpeg", func(b *bytes.Buffer) error { return jpeg.Encode(b, img, nil) }},
		{"gif", func(b *bytes.Buffer) error { return gif.Encode(b, img, nil) }},
	} {
		var buf bytes.Buffer
		if err := tc.encode(&buf); err != nil {
			t.Fatal(err)
		}
		got, mime, err := prepareDiscordAvatar(buf.Bytes())
		if err != nil || mime != "image/"+tc.format || !bytes.Equal(got, buf.Bytes()) {
			t.Errorf("expected %s passthrough, got %q, err=%v", tc.format, mime, err)
		}
	}
	var buf bytes.Buffer
	if err := avif.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	webp, err := base64.StdEncoding.DecodeString("UklGRh4AAABXRUJQVlA4TBEAAAAvAAAAAAdQsYZ1rP+BiOh/AAA=")
	if err != nil {
		t.Fatal(err)
	}
	for format, data := range map[string][]byte{"avif": buf.Bytes(), "webp": webp} {
		got, mime, err := prepareDiscordAvatar(data)
		if err != nil || mime != "image/png" {
			t.Fatalf("expected %s conversion to PNG, got %q, err=%v", format, mime, err)
		}
		if _, err := png.Decode(bytes.NewReader(got)); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := prepareDiscordAvatar([]byte("invalid")); err == nil {
		t.Fatal("expected invalid image to fail")
	}
}
