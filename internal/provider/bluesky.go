package provider

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"maps"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	_ "github.com/gen2brain/avif"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	blueskyapi "github.com/gymynnym/avash/internal/api/bluesky"
	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

const (
	EnvBlueskyIdentifier  = "BLUESKY_IDENTIFIER"
	EnvBlueskyAppPassword = "BLUESKY_APP_PASSWORD"
	EnvBlueskyServiceURL  = "BLUESKY_SERVICE_URL"

	blueskyMaxAvatarSize = 1_000_000
)

type BlueskyAPI interface {
	CreateSession(ctx context.Context, serviceURL, identifier, appPassword string) (*blueskyapi.Session, error)
	GetProfileRecord(ctx context.Context, session *blueskyapi.Session) (*blueskyapi.ProfileRecord, error)
	UploadBlob(ctx context.Context, session *blueskyapi.Session, mimeType string, data []byte) (*blueskyapi.Blob, error)
	PutProfileRecord(ctx context.Context, session *blueskyapi.Session, record map[string]any, swapRecord string) error
}

type BlueskyProvider struct {
	API BlueskyAPI
}

func NewBlueskyProvider(api BlueskyAPI) *BlueskyProvider {
	return &BlueskyProvider{API: api}
}

func (p *BlueskyProvider) Name() string {
	return config.TargetBluesky
}

func (p *BlueskyProvider) IsConfigured(getenv func(string) string) bool {
	return strings.TrimSpace(getenv(EnvBlueskyIdentifier)) != "" ||
		strings.TrimSpace(getenv(EnvBlueskyAppPassword)) != ""
}

func (p *BlueskyProvider) ValidateEnv(getenv func(string) string) error {
	_, _, _, err := parseBlueskyEnv(getenv)
	return err
}

func (p *BlueskyProvider) Sync(ctx context.Context, getenv func(string) string, img *avatar.Image) (SyncResult, error) {
	identifier, appPassword, serviceURL, err := parseBlueskyEnv(getenv)
	if err != nil {
		return SyncResult{}, err
	}

	payload, mimeType, err := prepareBlueskyAvatar(img.Path, img.Data)
	if err != nil {
		return SyncResult{}, err
	}

	session, err := p.API.CreateSession(ctx, serviceURL, identifier, appPassword)
	if err != nil {
		return SyncResult{}, err
	}

	existing, err := p.API.GetProfileRecord(ctx, session)
	if err != nil {
		return SyncResult{}, err
	}

	expectedCID := ComputeRawCIDv1(payload)
	if existing != nil && extractAvatarCID(existing.Value) == expectedCID {
		return SyncResult{
			Provider: p.Name(),
			Status:   StatusUnchanged,
			ImageID:  expectedCID,
			Tag:      img.Tag,
		}, nil
	}

	blob, err := p.API.UploadBlob(ctx, session, mimeType, payload)
	if err != nil {
		return SyncResult{}, err
	}

	record := make(map[string]any)
	var swapRecord string
	if existing != nil {
		maps.Copy(record, existing.Value)
		swapRecord = existing.CID
	}
	record["$type"] = blueskyapi.ProfileCollection
	record["avatar"] = blob

	if err := p.API.PutProfileRecord(ctx, session, record, swapRecord); err != nil {
		return SyncResult{}, err
	}

	return SyncResult{
		Provider: p.Name(),
		Status:   StatusUploaded,
		ImageID:  blob.Ref.Link,
		Tag:      img.Tag,
	}, nil
}

const (
	cidVersion1     byte = 0x01
	cidCodecRaw     byte = 0x55
	multihashSHA256 byte = 0x12
)

func ComputeRawCIDv1(data []byte) string {
	sum := sha256.Sum256(data)
	cidBytes := make([]byte, 4+len(sum))
	cidBytes[0] = cidVersion1
	cidBytes[1] = cidCodecRaw
	cidBytes[2] = multihashSHA256
	cidBytes[3] = byte(len(sum))
	copy(cidBytes[4:], sum[:])
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(cidBytes)
	return "b" + strings.ToLower(encoded)
}

func extractAvatarCID(record map[string]any) string {
	if record == nil {
		return ""
	}
	avatarMap, ok := record["avatar"].(map[string]any)
	if !ok {
		return ""
	}
	refMap, ok := avatarMap["ref"].(map[string]any)
	if !ok {
		return ""
	}
	link, ok := refMap["$link"].(string)
	if !ok {
		return ""
	}
	return link
}

func parseBlueskyEnv(getenv func(string) string) (string, string, string, error) {
	var errs []error
	identifier := strings.TrimSpace(getenv(EnvBlueskyIdentifier))
	if identifier == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s (your Bluesky handle or DID)", EnvBlueskyIdentifier))
	}

	appPassword := strings.TrimSpace(getenv(EnvBlueskyAppPassword))
	if appPassword == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s (create an App Password in Bluesky Settings)", EnvBlueskyAppPassword))
	}

	serviceURL := strings.TrimSpace(getenv(EnvBlueskyServiceURL))
	if serviceURL == "" {
		serviceURL = blueskyapi.DefaultServiceURL
	} else {
		parsed, err := url.Parse(serviceURL)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			errs = append(errs, fmt.Errorf("invalid %s: expected an http or https URL", EnvBlueskyServiceURL))
		}
	}

	if len(errs) > 0 {
		return "", "", "", errors.Join(errs...)
	}
	return identifier, appPassword, strings.TrimRight(serviceURL, "/"), nil
}

func prepareBlueskyAvatar(path string, data []byte) ([]byte, string, error) {
	mimeType := detectBlueskyInputMIME(path, data)
	if (mimeType == "image/png" || mimeType == "image/jpeg") && len(data) <= blueskyMaxAvatarSize {
		return data, mimeType, nil
	}

	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("bluesky requires PNG or JPEG images up to 1 MB; failed to decode %q for conversion: %w", path, err)
	}

	if mimeType != "image/jpeg" {
		var pngBuf bytes.Buffer
		if err := png.Encode(&pngBuf, decoded); err == nil && pngBuf.Len() <= blueskyMaxAvatarSize {
			return pngBuf.Bytes(), "image/png", nil
		}
	}

	if encoded, ok := encodeJPEGWithinLimit(decoded, []int{90, 82, 72, 60}); ok {
		return encoded, "image/jpeg", nil
	}

	for _, maxDim := range []int{2000, 1024, 512} {
		resized := resizeMaxDimension(decoded, maxDim)
		if encoded, ok := encodeJPEGWithinLimit(resized, []int{85, 72, 60}); ok {
			return encoded, "image/jpeg", nil
		}
	}

	return nil, "", fmt.Errorf("avatar image %q exceeds Bluesky 1 MB avatar size limit even after compression", path)
}

func detectBlueskyInputMIME(path string, data []byte) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".avif":
		return "image/avif"
	case ".gif":
		return "image/gif"
	default:
		return http.DetectContentType(data)
	}
}

func encodeJPEGWithinLimit(img image.Image, qualities []int) ([]byte, bool) {
	for _, quality := range qualities {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			continue
		}
		if buf.Len() <= blueskyMaxAvatarSize {
			return buf.Bytes(), true
		}
	}
	return nil, false
}

func resizeMaxDimension(src image.Image, maxDim int) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= maxDim && h <= maxDim {
		return src
	}
	var dstW, dstH int
	if w >= h {
		dstW = maxDim
		dstH = max(1, h*maxDim/w)
	} else {
		dstH = maxDim
		dstW = max(1, w*maxDim/h)
	}
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}
