package gravatar

import (
	"context"
	"fmt"
	"path/filepath"

	gravatarapi "github.com/gymynnym/avash/internal/api/gravatar"
	"github.com/gymynnym/avash/internal/avatar"
)

type SyncStatus string

const (
	StatusUnchanged SyncStatus = "unchanged"
	StatusSelected  SyncStatus = "selected"
	StatusUploaded  SyncStatus = "uploaded"
)

type API interface {
	ListAvatars(ctx context.Context, accessToken, emailHash string) ([]gravatarapi.Avatar, error)
	UploadAvatar(ctx context.Context, accessToken, emailHash, filename string, data []byte, selectAvatar bool) (*gravatarapi.Avatar, error)
	SelectAvatar(ctx context.Context, accessToken, imageID, emailHash string) error
	UpdateAvatarMetadata(ctx context.Context, accessToken, imageID, altText string) error
}

type Service struct {
	API API
}

type SyncResult struct {
	Status  SyncStatus
	ImageID string
	Tag     string
}

func NewService(api API) *Service {
	if api == nil {
		api = gravatarapi.NewClient()
	}
	return &Service{API: api}
}

func (s *Service) Sync(ctx context.Context, accessToken, emailHash string, img *avatar.Image) (SyncResult, error) {
	avatars, err := s.API.ListAvatars(ctx, accessToken, emailHash)
	if err != nil {
		return SyncResult{}, fmt.Errorf("failed to inspect current avatars: %w", err)
	}

	for _, existing := range avatars {
		if existing.AltText != img.Tag {
			continue
		}
		if existing.Selected {
			return SyncResult{
				Status:  StatusUnchanged,
				ImageID: existing.ImageID,
				Tag:     img.Tag,
			}, nil
		}
		if err := s.API.SelectAvatar(ctx, accessToken, existing.ImageID, emailHash); err != nil {
			return SyncResult{}, fmt.Errorf("failed to select existing avatar %q: %w", existing.ImageID, err)
		}
		return SyncResult{
			Status:  StatusSelected,
			ImageID: existing.ImageID,
			Tag:     img.Tag,
		}, nil
	}

	uploaded, err := s.API.UploadAvatar(ctx, accessToken, emailHash, filepath.Base(img.Path), img.Data, true)
	if err != nil {
		return SyncResult{}, fmt.Errorf("failed to upload avatar %q: %w", img.Path, err)
	}

	if uploaded.ImageID != "" {
		if err := s.API.UpdateAvatarMetadata(ctx, accessToken, uploaded.ImageID, img.Tag); err != nil {
			return SyncResult{}, fmt.Errorf("avatar uploaded (%s), but failed to store deduplication tag: %w", uploaded.ImageID, err)
		}
	}

	return SyncResult{
		Status:  StatusUploaded,
		ImageID: uploaded.ImageID,
		Tag:     img.Tag,
	}, nil
}
