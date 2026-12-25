package gravatar

import (
	"context"
	"testing"

	gravatarapi "github.com/gymynnym/avash/internal/api/gravatar"
	"github.com/gymynnym/avash/internal/avatar"
)

type fakeGravatarAPI struct {
	avatars       []gravatarapi.Avatar
	selectedID    string
	uploadedCount int
	patchedID     string
	patchedAlt    string
}

func (f *fakeGravatarAPI) ListAvatars(_ context.Context, _, _ string) ([]gravatarapi.Avatar, error) {
	return f.avatars, nil
}

func (f *fakeGravatarAPI) UploadAvatar(_ context.Context, _, _, _ string, _ []byte, _ bool) (*gravatarapi.Avatar, error) {
	f.uploadedCount++
	return &gravatarapi.Avatar{ImageID: "new-img", Selected: true}, nil
}

func (f *fakeGravatarAPI) SelectAvatar(_ context.Context, _, imageID, _ string) error {
	f.selectedID = imageID
	return nil
}

func (f *fakeGravatarAPI) UpdateAvatarMetadata(_ context.Context, _, imageID, altText string) error {
	f.patchedID = imageID
	f.patchedAlt = altText
	return nil
}

func TestServiceSyncDeduplication(t *testing.T) {
	img := &avatar.Image{
		Event: "weather",
		Key:   "rain",
		Path:  "avatars/weather/rain.png",
		Data:  []byte("png"),
		Hash:  "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		Tag:   "avash:weather/rain:0123456789ab",
	}

	t.Run("skips when matching avatar is already active", func(t *testing.T) {
		api := &fakeGravatarAPI{
			avatars: []gravatarapi.Avatar{
				{ImageID: "active-1", AltText: img.Tag, Selected: true},
			},
		}
		res, err := NewService(api).Sync(context.Background(), "tok", "hash", img)
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != StatusUnchanged || res.ImageID != "active-1" {
			t.Fatalf("unexpected result: %+v", res)
		}
		if api.uploadedCount != 0 || api.selectedID != "" {
			t.Fatalf("expected no API mutations, got uploads=%d selected=%q", api.uploadedCount, api.selectedID)
		}
	})

	t.Run("selects existing uploaded avatar when inactive", func(t *testing.T) {
		api := &fakeGravatarAPI{
			avatars: []gravatarapi.Avatar{
				{ImageID: "stored-1", AltText: img.Tag, Selected: false},
			},
		}
		res, err := NewService(api).Sync(context.Background(), "tok", "hash", img)
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != StatusSelected || res.ImageID != "stored-1" || api.selectedID != "stored-1" {
			t.Fatalf("unexpected select result: %+v (selectedID=%q)", res, api.selectedID)
		}
		if api.uploadedCount != 0 {
			t.Fatalf("expected zero uploads, got %d", api.uploadedCount)
		}
	})

	t.Run("uploads and tags new avatar when missing", func(t *testing.T) {
		api := &fakeGravatarAPI{}
		res, err := NewService(api).Sync(context.Background(), "tok", "hash", img)
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != StatusUploaded || res.ImageID != "new-img" {
			t.Fatalf("unexpected upload result: %+v", res)
		}
		if api.uploadedCount != 1 || api.patchedID != "new-img" || api.patchedAlt != img.Tag {
			t.Fatalf("expected upload + metadata tag, got uploads=%d patched=(%q,%q)", api.uploadedCount, api.patchedID, api.patchedAlt)
		}
	})
}
