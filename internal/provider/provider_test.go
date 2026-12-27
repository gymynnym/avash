package provider

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"strings"
	"testing"
	"time"

	blueskyapi "github.com/gymynnym/avash/internal/api/bluesky"
	gravatarapi "github.com/gymynnym/avash/internal/api/gravatar"
	slackapi "github.com/gymynnym/avash/internal/api/slack"
	"github.com/gymynnym/avash/internal/avatar"
)

type stubProvider struct {
	name       string
	configured bool
	envErr     error
	syncErr    error
	status     SyncStatus
	onSync     func()
}

func (s *stubProvider) Name() string                          { return s.name }
func (s *stubProvider) IsConfigured(func(string) string) bool { return s.configured }
func (s *stubProvider) ValidateEnv(func(string) string) error { return s.envErr }
func (s *stubProvider) Sync(_ context.Context, _ func(string) string, img *avatar.Image) (SyncResult, error) {
	if s.onSync != nil {
		s.onSync()
	}
	if s.syncErr != nil {
		return SyncResult{}, s.syncErr
	}
	return SyncResult{
		Provider: s.name,
		Status:   s.status,
		ImageID:  s.name + "-id",
		Tag:      img.Tag,
	}, nil
}

func TestRegistryResolve(t *testing.T) {
	p1 := &stubProvider{name: "gravatar", configured: true}
	p2 := &stubProvider{name: "bluesky", configured: false}
	reg := NewRegistry(p1, p2)

	t.Run("auto-detects configured providers when undefined", func(t *testing.T) {
		got, err := reg.Resolve(nil, false, func(string) string { return "" })
		if err != nil {
			t.Fatalf("Resolve failed: %v", err)
		}
		if len(got) != 1 || got[0].Name() != "gravatar" {
			t.Fatalf("expected only gravatar, got %+v", got)
		}
	})

	t.Run("returns empty slice when explicitly empty", func(t *testing.T) {
		got, err := reg.Resolve([]string{}, true, func(string) string { return "" })
		if err != nil {
			t.Fatalf("Resolve failed: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected zero providers, got %+v", got)
		}
	})

	t.Run("resolves explicit targets and rejects unknown or duplicates", func(t *testing.T) {
		got, err := reg.Resolve([]string{"bluesky", "gravatar"}, true, func(string) string { return "" })
		if err != nil || len(got) != 2 || got[0].Name() != "bluesky" || got[1].Name() != "gravatar" {
			t.Fatalf("unexpected explicit resolve: %+v, err=%v", got, err)
		}

		if _, err := reg.Resolve([]string{"unknown"}, true, func(string) string { return "" }); err == nil || !strings.Contains(err.Error(), "unknown target") {
			t.Fatalf("expected unknown target error, got %v", err)
		}

		if _, err := reg.Resolve([]string{"gravatar", "gravatar"}, true, func(string) string { return "" }); err == nil || !strings.Contains(err.Error(), "duplicate target") {
			t.Fatalf("expected duplicate target error, got %v", err)
		}
	})

	t.Run("returns validation errors when undefined and none configured", func(t *testing.T) {
		emptyReg := NewRegistry(&stubProvider{
			name:       "gravatar",
			configured: false,
			envErr:     errors.New("missing GRAVATAR_ACCESS_TOKEN"),
		})
		_, err := emptyReg.Resolve(nil, false, func(string) string { return "" })
		if err == nil || !strings.Contains(err.Error(), "missing GRAVATAR_ACCESS_TOKEN") {
			t.Fatalf("expected missing env error, got %v", err)
		}
	})
}

func TestSyncAllConcurrentAndPartialFailure(t *testing.T) {
	startedA := make(chan struct{})
	startedB := make(chan struct{})
	release := make(chan struct{})

	pa := &stubProvider{
		name:   "alpha",
		status: StatusUploaded,
		onSync: func() {
			close(startedA)
			<-release
		},
	}
	pb := &stubProvider{
		name:    "beta",
		syncErr: errors.New("boom"),
		onSync: func() {
			close(startedB)
			<-release
		},
	}

	img := &avatar.Image{Event: "set", Key: "pic", Path: "pic.png", Data: []byte("x"), Tag: "avash:set/pic:123"}
	done := make(chan struct{})
	var (
		results []SyncResult
		err     error
	)
	go func() {
		results, err = SyncAll(context.Background(), []Provider{pa, pb}, func(string) string { return "" }, img)
		close(done)
	}()

	select {
	case <-startedA:
	case <-time.After(2 * time.Second):
		t.Fatal("alpha did not start concurrently")
	}
	select {
	case <-startedB:
	case <-time.After(2 * time.Second):
		t.Fatal("beta did not start concurrently")
	}
	close(release)
	<-done

	if err == nil || !strings.Contains(err.Error(), "target beta: boom") {
		t.Fatalf("expected beta failure error, got %v", err)
	}
	if len(results) != 1 || results[0].Provider != "alpha" || results[0].Status != StatusUploaded {
		t.Fatalf("expected alpha result preserved on partial failure, got %+v", results)
	}
}

type fakeGravatarAPI struct {
	avatars       []gravatarapi.Avatar
	lastEmailHash string
}

func (f *fakeGravatarAPI) ListAvatars(_ context.Context, _, emailHash string) ([]gravatarapi.Avatar, error) {
	f.lastEmailHash = emailHash
	return f.avatars, nil
}

func (f *fakeGravatarAPI) UploadAvatar(_ context.Context, _, _, _ string, _ []byte, _ bool) (*gravatarapi.Avatar, error) {
	return &gravatarapi.Avatar{ImageID: "img-1", Selected: true}, nil
}

func (f *fakeGravatarAPI) SelectAvatar(_ context.Context, _, _, _ string) error { return nil }
func (f *fakeGravatarAPI) UpdateAvatarMetadata(_ context.Context, _, _, _ string) error {
	return nil
}

func TestGravatarProvider(t *testing.T) {
	api := &fakeGravatarAPI{}
	p := NewGravatarProvider(api)

	emptyEnv := func(string) string { return "" }
	if p.IsConfigured(emptyEnv) {
		t.Fatal("expected unconfigured with empty env")
	}
	if err := p.ValidateEnv(emptyEnv); err == nil {
		t.Fatal("expected validation error with empty env")
	}

	env := map[string]string{
		EnvGravatarAccessToken: "tok",
		EnvGravatarEmail:       "  User@Example.COM ",
	}
	getenv := func(k string) string { return env[k] }
	if !p.IsConfigured(getenv) {
		t.Fatal("expected configured when token and email present")
	}

	img := &avatar.Image{Event: "set", Key: "pic", Path: "pic.png", Data: []byte("png"), Tag: "avash:set/pic:abc"}
	res, err := p.Sync(context.Background(), getenv, img)
	if err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
	if res.Provider != "gravatar" || res.Status != StatusUploaded || res.ImageID != "img-1" {
		t.Fatalf("unexpected sync result: %+v", res)
	}
	wantHash := "b4c9a289323b21a01c3e940f150eb9b8c542587f1abfd8f0e1cc1ffc5e475514"
	if api.lastEmailHash != wantHash {
		t.Fatalf("expected hashed email %q, got %q", wantHash, api.lastEmailHash)
	}
}

type fakeBlueskyAPI struct {
	serviceURL     string
	profile        *blueskyapi.ProfileRecord
	uploadedMIME   string
	uploadedData   []byte
	uploadCalls    int
	putCalls       int
	lastPutRecord  map[string]any
	lastSwapRecord string
}

func (f *fakeBlueskyAPI) CreateSession(_ context.Context, serviceURL, identifier, _ string) (*blueskyapi.Session, error) {
	f.serviceURL = serviceURL
	return &blueskyapi.Session{
		DID:       "did:plc:testuser",
		Handle:    identifier,
		AccessJWT: "jwt-1",
		PDSURL:    serviceURL,
	}, nil
}

func (f *fakeBlueskyAPI) GetProfileRecord(_ context.Context, _ *blueskyapi.Session) (*blueskyapi.ProfileRecord, error) {
	return f.profile, nil
}

func (f *fakeBlueskyAPI) UploadBlob(_ context.Context, _ *blueskyapi.Session, mimeType string, data []byte) (*blueskyapi.Blob, error) {
	f.uploadCalls++
	f.uploadedMIME = mimeType
	f.uploadedData = append([]byte(nil), data...)
	return &blueskyapi.Blob{
		Type:     "blob",
		Ref:      blueskyapi.BlobRef{Link: ComputeRawCIDv1(data)},
		MimeType: mimeType,
		Size:     int64(len(data)),
	}, nil
}

func (f *fakeBlueskyAPI) PutProfileRecord(_ context.Context, _ *blueskyapi.Session, record map[string]any, swapRecord string) error {
	f.putCalls++
	f.lastPutRecord = record
	f.lastSwapRecord = swapRecord
	return nil
}

func TestBlueskyProvider(t *testing.T) {
	t.Run("validates environment variables and custom service URL", func(t *testing.T) {
		p := NewBlueskyProvider(&fakeBlueskyAPI{})
		emptyEnv := func(string) string { return "" }
		if p.IsConfigured(emptyEnv) {
			t.Fatal("expected unconfigured with empty env")
		}
		if err := p.ValidateEnv(emptyEnv); err == nil ||
			!strings.Contains(err.Error(), EnvBlueskyIdentifier) ||
			!strings.Contains(err.Error(), EnvBlueskyAppPassword) {
			t.Fatalf("expected missing env errors, got %v", err)
		}

		badURL := map[string]string{
			EnvBlueskyIdentifier:  "alice.bsky.social",
			EnvBlueskyAppPassword: "xxxx-xxxx-xxxx-xxxx",
			EnvBlueskyServiceURL:  "ftp://pds.example",
		}
		if err := p.ValidateEnv(func(k string) string { return badURL[k] }); err == nil || !strings.Contains(err.Error(), EnvBlueskyServiceURL) {
			t.Fatalf("expected invalid service URL error, got %v", err)
		}
	})

	t.Run("uploads preserving existing profile fields and deduplicates by CIDv1", func(t *testing.T) {
		api := &fakeBlueskyAPI{
			profile: &blueskyapi.ProfileRecord{
				CID: "bafyexisting",
				Value: map[string]any{
					"$type":       blueskyapi.ProfileCollection,
					"displayName": "Alice",
					"description": "Hello Bluesky",
				},
			},
		}
		p := NewBlueskyProvider(api)
		env := map[string]string{
			EnvBlueskyIdentifier:  "alice.bsky.social",
			EnvBlueskyAppPassword: "xxxx-xxxx-xxxx-xxxx",
			EnvBlueskyServiceURL:  "https://pds.example/",
		}
		getenv := func(k string) string { return env[k] }
		if !p.IsConfigured(getenv) {
			t.Fatal("expected configured provider")
		}

		img := &avatar.Image{Event: "set", Key: "pic", Path: "pic.png", Data: []byte("png-avatar"), Tag: "avash:set/pic:abc"}
		res, err := p.Sync(context.Background(), getenv, img)
		if err != nil {
			t.Fatalf("Sync failed: %v", err)
		}
		wantCID := ComputeRawCIDv1(img.Data)
		if !strings.HasPrefix(wantCID, "bafkrei") {
			t.Fatalf("expected bafkrei prefix for raw CIDv1, got %q", wantCID)
		}
		if res.Provider != "bluesky" || res.Status != StatusUploaded || res.ImageID != wantCID {
			t.Fatalf("unexpected sync result: %+v", res)
		}
		if api.serviceURL != "https://pds.example" || api.lastSwapRecord != "bafyexisting" {
			t.Fatalf("unexpected serviceURL=%q swapRecord=%q", api.serviceURL, api.lastSwapRecord)
		}
		if api.lastPutRecord["displayName"] != "Alice" || api.lastPutRecord["description"] != "Hello Bluesky" {
			t.Fatalf("expected existing profile fields preserved, got %+v", api.lastPutRecord)
		}

		api.profile = &blueskyapi.ProfileRecord{
			CID: "bafyafter",
			Value: map[string]any{
				"$type": blueskyapi.ProfileCollection,
				"avatar": map[string]any{
					"$type": "blob",
					"ref":   map[string]any{"$link": wantCID},
				},
			},
		}
		res, err = p.Sync(context.Background(), getenv, img)
		if err != nil {
			t.Fatalf("second Sync failed: %v", err)
		}
		if res.Status != StatusUnchanged || res.ImageID != wantCID || api.uploadCalls != 1 || api.putCalls != 1 {
			t.Fatalf("expected unchanged dedup, res=%+v uploads=%d puts=%d", res, api.uploadCalls, api.putCalls)
		}
	})

	t.Run("creates profile when missing and converts GIF to PNG", func(t *testing.T) {
		api := &fakeBlueskyAPI{profile: nil}
		p := NewBlueskyProvider(api)
		env := map[string]string{
			EnvBlueskyIdentifier:  "alice.bsky.social",
			EnvBlueskyAppPassword: "xxxx-xxxx-xxxx-xxxx",
		}
		getenv := func(k string) string { return env[k] }

		src := image.NewPaletted(image.Rect(0, 0, 16, 16), color.Palette{color.RGBA{R: 10, G: 20, B: 30, A: 255}})
		var gifBuf bytes.Buffer
		if err := gif.Encode(&gifBuf, src, nil); err != nil {
			t.Fatal(err)
		}

		img := &avatar.Image{Event: "set", Key: "anim", Path: "anim.gif", Data: gifBuf.Bytes(), Tag: "avash:set/anim:123"}
		res, err := p.Sync(context.Background(), getenv, img)
		if err != nil {
			t.Fatalf("GIF sync failed: %v", err)
		}
		if res.Status != StatusUploaded || api.uploadedMIME != "image/png" || api.lastSwapRecord != "" {
			t.Fatalf("expected converted PNG upload without swapRecord, res=%+v mime=%q swap=%q", res, api.uploadedMIME, api.lastSwapRecord)
		}
	})
}

type fakeSlackAPI struct {
	calls           int
	lastToken       string
	lastFilename    string
	lastContentType string
	lastData        []byte
	avatarHash      string
}

func (f *fakeSlackAPI) SetPhoto(_ context.Context, userToken, filename, contentType string, data []byte) (*slackapi.SetPhotoProfile, error) {
	f.calls++
	f.lastToken = userToken
	f.lastFilename = filename
	f.lastContentType = contentType
	f.lastData = append([]byte(nil), data...)
	hash := f.avatarHash
	if hash == "" {
		hash = "slackhash123"
	}
	return &slackapi.SetPhotoProfile{AvatarHash: hash}, nil
}

func TestSlackProvider(t *testing.T) {
	t.Run("validates user token and rejects bot token", func(t *testing.T) {
		p := NewSlackProvider(&fakeSlackAPI{})
		emptyEnv := func(string) string { return "" }
		if p.IsConfigured(emptyEnv) {
			t.Fatal("expected unconfigured with empty env")
		}
		if err := p.ValidateEnv(emptyEnv); err == nil || !strings.Contains(err.Error(), EnvSlackUserToken) {
			t.Fatalf("expected missing env error, got %v", err)
		}

		botEnv := map[string]string{EnvSlackUserToken: "xoxb-bot-token"}
		if err := p.ValidateEnv(func(k string) string { return botEnv[k] }); err == nil || !strings.Contains(err.Error(), "bot tokens") {
			t.Fatalf("expected bot token error, got %v", err)
		}
	})

	t.Run("uploads PNG and GIF directly and converts unsupported formats to PNG", func(t *testing.T) {
		api := &fakeSlackAPI{avatarHash: "abc123def456"}
		p := NewSlackProvider(api)
		env := map[string]string{EnvSlackUserToken: "slack-user-token"}
		getenv := func(k string) string { return env[k] }
		if !p.IsConfigured(getenv) {
			t.Fatal("expected configured provider")
		}

		pngImg := &avatar.Image{Event: "set", Key: "pic", Path: "avatars/pic.png", Data: []byte("png-avatar"), Tag: "avash:set/pic:abc"}
		res, err := p.Sync(context.Background(), getenv, pngImg)
		if err != nil {
			t.Fatalf("PNG sync failed: %v", err)
		}
		if res.Provider != "slack" || res.Status != StatusUploaded || res.ImageID != "abc123def456" {
			t.Fatalf("unexpected sync result: %+v", res)
		}
		if api.lastToken != "slack-user-token" || api.lastFilename != "pic.png" || api.lastContentType != "image/png" || string(api.lastData) != "png-avatar" {
			t.Fatalf("unexpected PNG upload: token=%q file=%q mime=%q data=%q", api.lastToken, api.lastFilename, api.lastContentType, string(api.lastData))
		}

		gifImg := &avatar.Image{Event: "set", Key: "anim", Path: "avatars/anim.gif", Data: []byte("gif-avatar"), Tag: "avash:set/anim:123"}
		if _, err := p.Sync(context.Background(), getenv, gifImg); err != nil {
			t.Fatalf("GIF sync failed: %v", err)
		}
		if api.lastFilename != "anim.gif" || api.lastContentType != "image/gif" {
			t.Fatalf("expected GIF passthrough, got file=%q mime=%q", api.lastFilename, api.lastContentType)
		}

		src := image.NewRGBA(image.Rect(0, 0, 8, 8))
		src.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, src); err != nil {
			t.Fatal(err)
		}
		webpNamed := &avatar.Image{Event: "set", Key: "modern", Path: "avatars/modern.webp", Data: encoded.Bytes(), Tag: "avash:set/modern:789"}
		if _, err := p.Sync(context.Background(), getenv, webpNamed); err != nil {
			t.Fatalf("WebP conversion sync failed: %v", err)
		}
		if api.lastFilename != "modern.png" || api.lastContentType != "image/png" {
			t.Fatalf("expected converted PNG upload, got file=%q mime=%q", api.lastFilename, api.lastContentType)
		}
		if _, err := png.Decode(bytes.NewReader(api.lastData)); err != nil {
			t.Fatalf("expected valid encoded PNG payload, got err=%v", err)
		}

		badWebp := &avatar.Image{Event: "set", Key: "broken", Path: "broken.webp", Data: []byte("not-an-image"), Tag: "avash:set/broken:000"}
		if _, err := p.Sync(context.Background(), getenv, badWebp); err == nil || !strings.Contains(err.Error(), "failed to decode") {
			t.Fatalf("expected decode error for invalid webp, got %v", err)
		}
	})
}
