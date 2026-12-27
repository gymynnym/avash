package provider

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"path/filepath"
	"strings"

	slackapi "github.com/gymynnym/avash/internal/api/slack"
	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

const EnvSlackUserToken = "SLACK_USER_TOKEN"

type SlackAPI interface {
	SetPhoto(ctx context.Context, userToken, filename, contentType string, data []byte) (*slackapi.SetPhotoProfile, error)
}

type SlackProvider struct {
	API SlackAPI
}

func NewSlackProvider(api SlackAPI) *SlackProvider {
	return &SlackProvider{API: api}
}

func (p *SlackProvider) Name() string {
	return config.TargetSlack
}

func (p *SlackProvider) IsConfigured(getenv func(string) string) bool {
	return strings.TrimSpace(getenv(EnvSlackUserToken)) != ""
}

func (p *SlackProvider) ValidateEnv(getenv func(string) string) error {
	_, err := parseSlackEnv(getenv)
	return err
}

func (p *SlackProvider) Sync(ctx context.Context, getenv func(string) string, img *avatar.Image) (SyncResult, error) {
	userToken, err := parseSlackEnv(getenv)
	if err != nil {
		return SyncResult{}, err
	}

	payload, filename, mimeType, err := prepareSlackAvatar(img.Path, img.Data)
	if err != nil {
		return SyncResult{}, err
	}

	profile, err := p.API.SetPhoto(ctx, userToken, filename, mimeType, payload)
	if err != nil {
		return SyncResult{}, err
	}

	var imageID string
	if profile != nil {
		imageID = profile.AvatarHash
	}

	return SyncResult{
		Provider: p.Name(),
		Status:   StatusUploaded,
		ImageID:  imageID,
		Tag:      img.Tag,
	}, nil
}

func parseSlackEnv(getenv func(string) string) (string, error) {
	userToken := strings.TrimSpace(getenv(EnvSlackUserToken))
	if userToken == "" {
		return "", fmt.Errorf("missing required environment variable %s (Slack User OAuth Token with users.profile:write scope)", EnvSlackUserToken)
	}
	if strings.HasPrefix(userToken, "xoxb-") {
		return "", fmt.Errorf("invalid %s: bot tokens (xoxb-) cannot call users.setPhoto; use a User OAuth Token (xoxp-)", EnvSlackUserToken)
	}
	return userToken, nil
}

func prepareSlackAvatar(path string, data []byte) ([]byte, string, string, error) {
	mimeType := detectSlackInputMIME(path, data)
	if mimeType == "image/png" || mimeType == "image/jpeg" || mimeType == "image/gif" {
		filename := filepath.Base(path)
		if filename == "" || filename == "." || filename == string(filepath.Separator) {
			filename = "avatar" + slackExtensionForMIME(mimeType)
		}
		return data, filename, mimeType, nil
	}

	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", "", fmt.Errorf("slack requires PNG, JPEG, or GIF images; failed to decode %q for conversion: %w", path, err)
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, decoded); err != nil {
		return nil, "", "", fmt.Errorf("failed to encode %q as PNG for slack: %w", path, err)
	}

	base := filepath.Base(path)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if stem == "" || stem == "." || stem == string(filepath.Separator) {
		stem = "avatar"
	}
	return pngBuf.Bytes(), stem + ".png", "image/png", nil
}

func detectSlackInputMIME(path string, data []byte) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".avif":
		return "image/avif"
	default:
		return http.DetectContentType(data)
	}
}

func slackExtensionForMIME(mimeType string) string {
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	default:
		return ".png"
	}
}
