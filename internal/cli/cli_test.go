package cli

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	blueskyapi "github.com/gymynnym/avash/internal/api/bluesky"
	gravatarapi "github.com/gymynnym/avash/internal/api/gravatar"
	slackapi "github.com/gymynnym/avash/internal/api/slack"
	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/provider"
)

type stubGravatarAPI struct {
	avatars       []gravatarapi.Avatar
	uploaded      int
	selected      string
	taggedAlt     string
	lastEmailHash string
}

func (s *stubGravatarAPI) ListAvatars(_ context.Context, _, emailHash string) ([]gravatarapi.Avatar, error) {
	s.lastEmailHash = emailHash
	return s.avatars, nil
}

func (s *stubGravatarAPI) UploadAvatar(_ context.Context, _, _, _ string, _ []byte, _ bool) (*gravatarapi.Avatar, error) {
	s.uploaded++
	return &gravatarapi.Avatar{ImageID: "uploaded-1", Selected: true}, nil
}

func (s *stubGravatarAPI) SelectAvatar(_ context.Context, _, imageID, _ string) error {
	s.selected = imageID
	return nil
}

func (s *stubGravatarAPI) UpdateAvatarMetadata(_ context.Context, _, _, altText string) error {
	s.taggedAlt = altText
	return nil
}

type stubBlueskyAPI struct {
	profile  *blueskyapi.ProfileRecord
	uploaded int
}

func (s *stubBlueskyAPI) CreateSession(_ context.Context, serviceURL, identifier, _ string) (*blueskyapi.Session, error) {
	return &blueskyapi.Session{
		DID:       "did:plc:stub",
		Handle:    identifier,
		AccessJWT: "jwt-stub",
		PDSURL:    serviceURL,
	}, nil
}

func (s *stubBlueskyAPI) GetProfileRecord(_ context.Context, _ *blueskyapi.Session) (*blueskyapi.ProfileRecord, error) {
	return s.profile, nil
}

func (s *stubBlueskyAPI) UploadBlob(_ context.Context, _ *blueskyapi.Session, mimeType string, data []byte) (*blueskyapi.Blob, error) {
	s.uploaded++
	return &blueskyapi.Blob{
		Type:     "blob",
		Ref:      blueskyapi.BlobRef{Link: provider.ComputeRawCIDv1(data)},
		MimeType: mimeType,
		Size:     int64(len(data)),
	}, nil
}

func (s *stubBlueskyAPI) PutProfileRecord(_ context.Context, _ *blueskyapi.Session, record map[string]any, _ string) error {
	if blob, ok := record["avatar"].(*blueskyapi.Blob); ok {
		s.profile = &blueskyapi.ProfileRecord{
			CID: "bafyupdated",
			Value: map[string]any{
				"$type": blueskyapi.ProfileCollection,
				"avatar": map[string]any{
					"$type": "blob",
					"ref":   map[string]any{"$link": blob.Ref.Link},
				},
			},
		}
	}
	return nil
}

type stubSlackAPI struct {
	uploaded int
}

func (s *stubSlackAPI) SetPhoto(_ context.Context, _, _, _ string, _ []byte) (*slackapi.SetPhotoProfile, error) {
	s.uploaded++
	return &slackapi.SetPhotoProfile{AvatarHash: "slack-hash-1"}, nil
}

type stubDiscordAPI struct {
	uploads int
}

func (s *stubDiscordAPI) UpdateAvatar(_ context.Context, token, mimeType string, data []byte) (string, error) {
	s.uploads++
	if token != "test-token" || mimeType != "image/png" || len(data) == 0 {
		return "", errors.New("unexpected Discord upload")
	}
	return "discord-hash", nil
}

type stubOAuthAPI struct {
	exchangedCode string
	token         string
}

func (s *stubOAuthAPI) AuthorizeURL(clientID, redirectURI, state string) string {
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("state", state)
	return "https://auth.example/authorize?" + params.Encode()
}

func (s *stubOAuthAPI) ExchangeCode(_ context.Context, _, _, _, code string) (*gravatarapi.TokenResponse, error) {
	s.exchangedCode = code
	return &gravatarapi.TokenResponse{AccessToken: s.token}, nil
}

func TestRunCommandValidationAndExecution(t *testing.T) {
	t.Run("fails on missing env vars", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "avash.toml")
		if err := os.WriteFile(cfgPath, []byte("[event]\npriority = []\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		err := Execute(context.Background(), []string{"run", "-c", cfgPath}, Options{
			Stdout: &stdout,
			Stderr: &stderr,
			Getenv: func(string) string { return "" },
		})
		if err == nil || !strings.Contains(err.Error(), EnvGravatarAccessToken) || !strings.Contains(err.Error(), EnvGravatarEmail) {
			t.Fatalf("expected missing env error, got %v", err)
		}
	})

	t.Run("fails on invalid email format", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "avash.toml")
		if err := os.WriteFile(cfgPath, []byte("[event]\npriority = []\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		err := Execute(context.Background(), []string{"run", "-c", cfgPath}, Options{
			Stdout: &bytes.Buffer{},
			Stderr: &bytes.Buffer{},
			Getenv: func(k string) string {
				if k == EnvGravatarAccessToken {
					return "secret-token"
				}
				if k == EnvGravatarEmail {
					return "not-an-email"
				}
				return ""
			},
		})
		if err == nil || !strings.Contains(err.Error(), "invalid GRAVATAR_EMAIL") {
			t.Fatalf("expected invalid email error, got %v", err)
		}
	})

	t.Run("skips without error when targets is empty in config or via flag", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "avash.toml")
		if err := os.WriteFile(cfgPath, []byte("targets = []\n[event]\npriority = []\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout bytes.Buffer
		if err := Execute(context.Background(), []string{"run", "-c", cfgPath}, Options{
			Stdout: &stdout,
			Stderr: &bytes.Buffer{},
			Getenv: func(string) string { return "" },
		}); err != nil {
			t.Fatalf("expected empty targets to succeed without env, got %v", err)
		}
		if !strings.Contains(stdout.String(), "No targets configured") {
			t.Fatalf("unexpected output: %q", stdout.String())
		}

		if err := os.WriteFile(cfgPath, []byte("targets = [\"gravatar\"]\n[event]\npriority = []\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		stdout.Reset()
		if err := Execute(context.Background(), []string{"run", "-c", cfgPath, "-t", ""}, Options{
			Stdout: &stdout,
			Stderr: &bytes.Buffer{},
			Getenv: func(string) string { return "" },
		}); err != nil {
			t.Fatalf("expected empty -t flag to override config and skip, got %v", err)
		}
		if !strings.Contains(stdout.String(), "No targets configured") {
			t.Fatalf("unexpected output for empty -t: %q", stdout.String())
		}
	})

	t.Run("hashes email automatically, uploads new avatar, then skips duplicate run", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "avash.toml")
		avatarDir := filepath.Join(dir, "avatars")
		imgPath := filepath.Join(avatarDir, "weekday", "fri.png")
		if err := os.MkdirAll(filepath.Dir(imgPath), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(imgPath, []byte("friday-avatar"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cfgPath, []byte(`
timezone = "UTC"
[event]
priority = ["weekday"]
[event.weekday]
allowed = ["fri"]
`), 0o600); err != nil {
			t.Fatal(err)
		}

		api := &stubGravatarAPI{}
		env := map[string]string{
			EnvGravatarAccessToken: "secret-token",
			EnvGravatarEmail:       "  User@Example.COM ",
		}
		friday := time.Date(2026, time.December, 25, 12, 0, 0, 0, time.UTC)

		var stdout bytes.Buffer
		opts := Options{
			Stdout:      &stdout,
			Stderr:      &bytes.Buffer{},
			Getenv:      func(k string) string { return env[k] },
			Now:         func() time.Time { return friday },
			GravatarAPI: api,
		}
		if err := Execute(context.Background(), []string{"run", "-c", cfgPath, "-d", avatarDir}, opts); err != nil {
			t.Fatalf("first run failed: %v", err)
		}
		wantHash := "b4c9a289323b21a01c3e940f150eb9b8c542587f1abfd8f0e1cc1ffc5e475514"
		if api.lastEmailHash != wantHash {
			t.Fatalf("expected hashed email %q, got %q", wantHash, api.lastEmailHash)
		}
		if api.uploaded != 1 || !strings.Contains(stdout.String(), "uploaded and activated") {
			t.Fatalf("expected upload on first run, stdout=%q uploads=%d", stdout.String(), api.uploaded)
		}

		loaded, err := avatar.Load(imgPath, "weekday", "fri")
		if err != nil {
			t.Fatal(err)
		}
		api.avatars = []gravatarapi.Avatar{{ImageID: "uploaded-1", AltText: loaded.Tag, Selected: true}}
		stdout.Reset()
		if err := Execute(context.Background(), []string{"run", "--config-file", cfgPath, "--avatar-dir", avatarDir}, opts); err != nil {
			t.Fatalf("second run failed: %v", err)
		}
		if api.uploaded != 1 || !strings.Contains(stdout.String(), "unchanged") {
			t.Fatalf("expected unchanged on second run, stdout=%q uploads=%d", stdout.String(), api.uploaded)
		}
	})

	t.Run("falls back to default_avatar when no event matches", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "avash.toml")
		avatarDir := filepath.Join(dir, "avatars")
		defaultPath := filepath.Join(avatarDir, "default.png")
		if err := os.MkdirAll(avatarDir, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(defaultPath, []byte("default-avatar-bytes"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cfgPath, []byte(`
timezone = "UTC"
default_avatar = "default.png"

[event]
priority = ["weekday"]

[event.weekday]
allowed = ["mon"]
`), 0o600); err != nil {
			t.Fatal(err)
		}

		api := &stubGravatarAPI{}
		env := map[string]string{
			EnvGravatarAccessToken: "secret-token",
			EnvGravatarEmail:       "user@example.com",
		}
		friday := time.Date(2026, time.December, 25, 12, 0, 0, 0, time.UTC)

		var stdout bytes.Buffer
		opts := Options{
			Stdout:      &stdout,
			Stderr:      &bytes.Buffer{},
			Getenv:      func(k string) string { return env[k] },
			Now:         func() time.Time { return friday },
			GravatarAPI: api,
		}

		if err := Execute(context.Background(), []string{"run", "-c", cfgPath, "-d", avatarDir, "--dry-run"}, opts); err != nil {
			t.Fatalf("dry-run fallback failed: %v", err)
		}
		if api.uploaded != 0 || !strings.Contains(stdout.String(), "falling back to default avatar") {
			t.Fatalf("expected dry-run fallback message, stdout=%q uploads=%d", stdout.String(), api.uploaded)
		}

		stdout.Reset()
		if err := Execute(context.Background(), []string{"run", "-c", cfgPath, "-d", avatarDir}, opts); err != nil {
			t.Fatalf("fallback upload failed: %v", err)
		}
		if api.uploaded != 1 || !strings.Contains(stdout.String(), "uploaded and activated") {
			t.Fatalf("expected default avatar upload, stdout=%q uploads=%d", stdout.String(), api.uploaded)
		}

		loaded, err := avatar.Load(defaultPath, "default", "default")
		if err != nil {
			t.Fatal(err)
		}
		api.avatars = []gravatarapi.Avatar{{ImageID: "uploaded-1", AltText: loaded.Tag, Selected: true}}
		stdout.Reset()
		if err := Execute(context.Background(), []string{"run", "-c", cfgPath, "-d", avatarDir}, opts); err != nil {
			t.Fatalf("second fallback run failed: %v", err)
		}
		if api.uploaded != 1 || !strings.Contains(stdout.String(), "already active") {
			t.Fatalf("expected unchanged default avatar on second run, stdout=%q uploads=%d", stdout.String(), api.uploaded)
		}
	})
}

func TestAuthCommandManualAndCallbackHandler(t *testing.T) {
	t.Run("manual code prompt for non-loopback redirect URI", func(t *testing.T) {
		oauth := &stubOAuthAPI{token: "oauth-token-1"}
		var stdout bytes.Buffer
		env := map[string]string{
			EnvGravatarClientID:     "client-1",
			EnvGravatarClientSecret: "secret-1",
			EnvGravatarRedirectURI:  "https://example.com/callback",
		}
		err := Execute(context.Background(), []string{"auth"}, Options{
			Stdin:    strings.NewReader("manual-code-123\n"),
			Stdout:   &stdout,
			Stderr:   &bytes.Buffer{},
			Getenv:   func(k string) string { return env[k] },
			OAuthAPI: oauth,
		})
		if err != nil {
			t.Fatalf("manual auth failed: %v", err)
		}
		if oauth.exchangedCode != "manual-code-123" || !strings.Contains(stdout.String(), "GRAVATAR_ACCESS_TOKEN=oauth-token-1") {
			t.Fatalf("unexpected manual auth result: code=%q stdout=%q", oauth.exchangedCode, stdout.String())
		}
	})

	t.Run("callback handler validates state and extracts code", func(t *testing.T) {
		var gotCode string
		var gotErr error
		handler := newOAuthCallbackHandler("expected-state", func(code string, err error) {
			gotCode = code
			gotErr = err
		})

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/callback?code=abc&state=wrong-state", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || gotErr == nil || !strings.Contains(gotErr.Error(), "state mismatch") {
			t.Fatalf("expected state mismatch error, status=%d err=%v", rec.Code, gotErr)
		}

		gotCode, gotErr = "", nil
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, "/callback?code=valid-code&state=expected-state", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || gotErr != nil || gotCode != "valid-code" {
			t.Fatalf("expected valid callback, status=%d code=%q err=%v", rec.Code, gotCode, gotErr)
		}
	})
}

func TestGenerateCommand(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "base.png")
	avatarDir := filepath.Join(dir, "avatars")
	overlayDir := filepath.Join(dir, "overlays")
	cfgPath := filepath.Join(dir, "avash.toml")

	writePNG := func(path string, col color.NRGBA) {
		t.Helper()
		img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
		for y := range 64 {
			for x := range 64 {
				img.SetNRGBA(x, y, col)
			}
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, img); err != nil {
			_ = file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}

	writePNG(basePath, color.NRGBA{R: 50, G: 100, B: 150, A: 255})
	writePNG(filepath.Join(overlayDir, "weekday", "mon.png"), color.NRGBA{R: 255, G: 255, B: 255, A: 120})

	if err := os.WriteFile(cfgPath, []byte(`
[event]
priority = ["weekday", "date"]

[event.weekday]
allowed = ["mon"]

[event.date]
allowed = ["12-25"]
`), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("fails when base avatar is missing", func(t *testing.T) {
		err := Execute(context.Background(), []string{"generate", "-c", cfgPath, "-d", avatarDir}, Options{
			Stdout: &bytes.Buffer{},
			Stderr: &bytes.Buffer{},
		})
		if err == nil || !strings.Contains(err.Error(), "missing base avatar path") {
			t.Fatalf("expected missing base avatar error, got %v", err)
		}
	})

	t.Run("generates avatars with -a and --avatar-dir and skips missing overlays and existing files", func(t *testing.T) {
		var stdout bytes.Buffer
		err := Execute(context.Background(), []string{"generate", "-c", cfgPath, "-b", basePath, "-a", avatarDir, "-o", overlayDir}, Options{
			Stdout: &stdout,
			Stderr: &bytes.Buffer{},
		})
		if err != nil {
			t.Fatalf("generate command failed: %v", err)
		}
		if !strings.Contains(stdout.String(), "Summary: 1 generated, 0 skipped (exists), 1 skipped (no overlay).") {
			t.Fatalf("unexpected generate output:\n%s", stdout.String())
		}
		if _, err := os.Stat(filepath.Join(avatarDir, "weekday", "mon.png")); err != nil {
			t.Fatalf("expected weekday/mon.png to exist: %v", err)
		}
		if _, err := os.Stat(filepath.Join(avatarDir, "date", "12-25.png")); !os.IsNotExist(err) {
			t.Fatal("expected date/12-25.png not to exist without overlay file")
		}

		stdout.Reset()
		err = Execute(context.Background(), []string{"generate", "--config-file", cfgPath, "--base", basePath, "--avatar-dir", avatarDir, "--overlay-dir", overlayDir}, Options{
			Stdout: &stdout,
			Stderr: &bytes.Buffer{},
		})
		if err != nil {
			t.Fatalf("second generate command failed: %v", err)
		}
		if !strings.Contains(stdout.String(), "Summary: 0 generated, 1 skipped (exists), 1 skipped (no overlay).") {
			t.Fatalf("unexpected rerun output:\n%s", stdout.String())
		}
	})

	t.Run("help prints short and long flags on a single line", func(t *testing.T) {
		var generateHelp bytes.Buffer
		if err := Execute(context.Background(), []string{"generate", "--help"}, Options{
			Stdout: &bytes.Buffer{},
			Stderr: &generateHelp,
		}); err != nil {
			t.Fatalf("generate --help failed: %v", err)
		}
		got := generateHelp.String()
		if !strings.Contains(got, "-c, --config-file <path>") || strings.Count(got, "--config-file") != 1 {
			t.Fatalf("expected single-line -c, --config-file in generate help:\n%s", got)
		}
		if !strings.Contains(got, "-a, --avatar-dir <dir>") || strings.Count(got, "--avatar-dir") != 1 {
			t.Fatalf("expected single-line -a, --avatar-dir in generate help:\n%s", got)
		}

		var runHelp bytes.Buffer
		if err := Execute(context.Background(), []string{"run", "--help"}, Options{
			Stdout: &bytes.Buffer{},
			Stderr: &runHelp,
		}); err != nil {
			t.Fatalf("run --help failed: %v", err)
		}
		gotRun := runHelp.String()
		if !strings.Contains(gotRun, "-c, --config-file <path>") || strings.Count(gotRun, "--config-file") != 1 {
			t.Fatalf("expected single-line -c, --config-file in run help:\n%s", gotRun)
		}
		if !strings.Contains(gotRun, "-t, --target <list>") || strings.Count(gotRun, "--target") != 1 {
			t.Fatalf("expected single-line -t, --target in run help:\n%s", gotRun)
		}

		var setHelp bytes.Buffer
		if err := Execute(context.Background(), []string{"set", "--help"}, Options{
			Stdout: &bytes.Buffer{},
			Stderr: &setHelp,
		}); err != nil {
			t.Fatalf("set --help failed: %v", err)
		}
		gotSet := setHelp.String()
		if !strings.Contains(gotSet, "-t, --target <list>") || strings.Count(gotSet, "--target") != 1 {
			t.Fatalf("expected single-line -t, --target in set help:\n%s", gotSet)
		}
	})
}

func TestDiscordTarget(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "avash.toml")
	if err := os.WriteFile(cfgPath, []byte(`targets = ["discord"]
[event]
priority = ["month"]
[event.month]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "month"), 0o750); err != nil {
		t.Fatal(err)
	}
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "month", "jan.png")
	if err := os.WriteFile(path, img.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	api := &stubDiscordAPI{}
	var stdout bytes.Buffer
	env := map[string]string{"DISCORD_BOT_TOKEN": " test-token "}
	opts := Options{
		DiscordAPI: api,
		Stdout:     &stdout,
		Getenv:     func(k string) string { return env[k] },
		Now:        func() time.Time { return time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC) },
	}
	for _, args := range [][]string{
		{"run", "-c", cfgPath, "-d", dir},
		{"set", path},
		{"set", path, "-t", "discord"},
	} {
		stdout.Reset()
		before := api.uploads
		if err := Execute(t.Context(), append(args, "--dry-run"), opts); err != nil {
			t.Fatal(err)
		}
		if api.uploads != before || !strings.Contains(stdout.String(), "targets=[discord]") {
			t.Fatalf("unexpected dry run for %v: %s", args, stdout.String())
		}
		stdout.Reset()
		if err := Execute(t.Context(), args, opts); err != nil {
			t.Fatal(err)
		}
		if api.uploads != before+1 || !strings.Contains(stdout.String(), "[discord]: uploaded") || !strings.Contains(stdout.String(), "image_id=discord-hash") {
			t.Fatalf("unexpected sync for %v: %s", args, stdout.String())
		}
	}
}

func TestSetCommand(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "festive-hat.png")
	if err := os.WriteFile(imgPath, []byte("festive-avatar-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	env := map[string]string{
		EnvGravatarAccessToken: "secret-token",
		EnvGravatarEmail:       "user@example.com",
	}

	t.Run("uploads without config file, supports flags after image path, and deduplicates", func(t *testing.T) {
		api := &stubGravatarAPI{}
		var stdout bytes.Buffer
		opts := Options{
			Stdout:      &stdout,
			Stderr:      &bytes.Buffer{},
			Getenv:      func(k string) string { return env[k] },
			GravatarAPI: api,
		}

		if err := Execute(context.Background(), []string{"set", imgPath, "-t", "gravatar", "--dry-run"}, opts); err != nil {
			t.Fatalf("set dry-run failed: %v", err)
		}
		if api.uploaded != 0 || !strings.Contains(stdout.String(), "targets=[gravatar]") {
			t.Fatalf("unexpected dry-run output=%q uploads=%d", stdout.String(), api.uploaded)
		}

		stdout.Reset()
		if err := Execute(context.Background(), []string{"set", imgPath}, opts); err != nil {
			t.Fatalf("set upload failed: %v", err)
		}
		if api.uploaded != 1 || !strings.Contains(stdout.String(), "uploaded and activated") {
			t.Fatalf("expected upload, output=%q uploads=%d", stdout.String(), api.uploaded)
		}

		loaded, err := avatar.Load(imgPath, "set", "festive-hat")
		if err != nil {
			t.Fatal(err)
		}
		api.avatars = []gravatarapi.Avatar{{ImageID: "uploaded-1", AltText: loaded.Tag, Selected: true}}
		stdout.Reset()
		if err := Execute(context.Background(), []string{"set", "-t", "gravatar", imgPath}, opts); err != nil {
			t.Fatalf("second set failed: %v", err)
		}
		if api.uploaded != 1 || !strings.Contains(stdout.String(), "already active") {
			t.Fatalf("expected unchanged on second set, output=%q uploads=%d", stdout.String(), api.uploaded)
		}
	})

	t.Run("respects empty targets in config and errors on missing explicit config or image", func(t *testing.T) {
		cfgPath := filepath.Join(dir, "empty.toml")
		if err := os.WriteFile(cfgPath, []byte("targets = []\n[event]\npriority = []\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout bytes.Buffer
		if err := Execute(context.Background(), []string{"set", "-c", cfgPath, imgPath}, Options{
			Stdout: &stdout,
			Stderr: &bytes.Buffer{},
			Getenv: func(string) string { return "" },
		}); err != nil {
			t.Fatalf("expected empty targets to skip cleanly, got %v", err)
		}
		if !strings.Contains(stdout.String(), "No targets configured") {
			t.Fatalf("unexpected output: %q", stdout.String())
		}

		if err := Execute(context.Background(), []string{"set", "-c", filepath.Join(dir, "missing.toml"), imgPath}, Options{
			Stdout: &bytes.Buffer{},
			Stderr: &bytes.Buffer{},
			Getenv: func(k string) string { return env[k] },
		}); err == nil {
			t.Fatal("expected error for missing explicit config file")
		}

		if err := Execute(context.Background(), []string{"set"}, Options{
			Stdout: &bytes.Buffer{},
			Stderr: &bytes.Buffer{},
			Getenv: func(k string) string { return env[k] },
		}); err == nil || !strings.Contains(err.Error(), "missing required avatar image path") {
			t.Fatalf("expected missing image path error, got %v", err)
		}
	})

	t.Run("syncs gravatar, bluesky, and slack concurrently and auto-detects single configured target", func(t *testing.T) {
		gAPI := &stubGravatarAPI{}
		bAPI := &stubBlueskyAPI{}
		sAPI := &stubSlackAPI{}
		allEnv := map[string]string{
			EnvGravatarAccessToken:         "secret-token",
			EnvGravatarEmail:               "user@example.com",
			provider.EnvBlueskyIdentifier:  "alice.bsky.social",
			provider.EnvBlueskyAppPassword: "xxxx-xxxx-xxxx-xxxx",
			provider.EnvSlackUserToken:     "slack-user-token",
		}
		var stdout bytes.Buffer
		opts := Options{
			Stdout:      &stdout,
			Stderr:      &bytes.Buffer{},
			Getenv:      func(k string) string { return allEnv[k] },
			GravatarAPI: gAPI,
			BlueskyAPI:  bAPI,
			SlackAPI:    sAPI,
		}
		if err := Execute(context.Background(), []string{"set", imgPath, "-t", "gravatar,bluesky,slack"}, opts); err != nil {
			t.Fatalf("multi-target set failed: %v", err)
		}
		if gAPI.uploaded != 1 || bAPI.uploaded != 1 || sAPI.uploaded != 1 ||
			!strings.Contains(stdout.String(), "[gravatar]: uploaded and activated") ||
			!strings.Contains(stdout.String(), "[bluesky]: uploaded and activated") ||
			!strings.Contains(stdout.String(), "[slack]: uploaded and activated") {
			t.Fatalf("unexpected multi-target output=%q gUploads=%d bUploads=%d sUploads=%d", stdout.String(), gAPI.uploaded, bAPI.uploaded, sAPI.uploaded)
		}

		stdout.Reset()
		blueskyOnlyEnv := map[string]string{
			provider.EnvBlueskyIdentifier:  "alice.bsky.social",
			provider.EnvBlueskyAppPassword: "xxxx-xxxx-xxxx-xxxx",
		}
		opts.Getenv = func(k string) string { return blueskyOnlyEnv[k] }
		if err := Execute(context.Background(), []string{"set", imgPath}, opts); err != nil {
			t.Fatalf("bluesky-only auto-detect set failed: %v", err)
		}
		if gAPI.uploaded != 1 || bAPI.uploaded != 1 || sAPI.uploaded != 1 || !strings.Contains(stdout.String(), "[bluesky]: avatar is already active") {
			t.Fatalf("expected bluesky unchanged without other uploads, output=%q gUploads=%d bUploads=%d sUploads=%d", stdout.String(), gAPI.uploaded, bAPI.uploaded, sAPI.uploaded)
		}

		stdout.Reset()
		slackOnlyEnv := map[string]string{
			provider.EnvSlackUserToken: "slack-user-token",
		}
		opts.Getenv = func(k string) string { return slackOnlyEnv[k] }
		if err := Execute(context.Background(), []string{"set", imgPath}, opts); err != nil {
			t.Fatalf("slack-only auto-detect set failed: %v", err)
		}
		if gAPI.uploaded != 1 || bAPI.uploaded != 1 || sAPI.uploaded != 2 || !strings.Contains(stdout.String(), "[slack]: uploaded and activated") {
			t.Fatalf("expected slack upload without other uploads, output=%q gUploads=%d bUploads=%d sUploads=%d", stdout.String(), gAPI.uploaded, bAPI.uploaded, sAPI.uploaded)
		}
	})
}
