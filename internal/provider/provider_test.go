package provider

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	gravatarapi "github.com/gymynnym/avash/internal/api/gravatar"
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
