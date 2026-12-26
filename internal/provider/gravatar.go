package provider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
	"github.com/gymynnym/avash/internal/gravatar"
)

const (
	EnvGravatarAccessToken = "GRAVATAR_ACCESS_TOKEN"
	EnvGravatarEmail       = "GRAVATAR_EMAIL"
)

type GravatarProvider struct {
	API gravatar.API
}

func NewGravatarProvider(api gravatar.API) *GravatarProvider {
	return &GravatarProvider{API: api}
}

func (p *GravatarProvider) Name() string {
	return config.TargetGravatar
}

func (p *GravatarProvider) IsConfigured(getenv func(string) string) bool {
	return strings.TrimSpace(getenv(EnvGravatarAccessToken)) != "" ||
		strings.TrimSpace(getenv(EnvGravatarEmail)) != ""
}

func (p *GravatarProvider) ValidateEnv(getenv func(string) string) error {
	_, _, err := parseGravatarEnv(getenv)
	return err
}

func (p *GravatarProvider) Sync(ctx context.Context, getenv func(string) string, img *avatar.Image) (SyncResult, error) {
	accessToken, emailHash, err := parseGravatarEnv(getenv)
	if err != nil {
		return SyncResult{}, err
	}

	svc := gravatar.NewService(p.API)
	res, err := svc.Sync(ctx, accessToken, emailHash, img)
	if err != nil {
		return SyncResult{}, err
	}

	return SyncResult{
		Provider: p.Name(),
		Status:   mapGravatarStatus(res.Status),
		ImageID:  res.ImageID,
		Tag:      res.Tag,
	}, nil
}

func mapGravatarStatus(status gravatar.SyncStatus) SyncStatus {
	switch status {
	case gravatar.StatusUnchanged:
		return StatusUnchanged
	case gravatar.StatusSelected:
		return StatusSelected
	default:
		return StatusUploaded
	}
}

func parseGravatarEnv(getenv func(string) string) (string, string, error) {
	var errs []error
	accessToken := strings.TrimSpace(getenv(EnvGravatarAccessToken))
	if accessToken == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s (obtain a token with 'avash auth')", EnvGravatarAccessToken))
	}

	email := strings.TrimSpace(getenv(EnvGravatarEmail))
	var emailHash string
	if email == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s (your Gravatar account email address)", EnvGravatarEmail))
	} else {
		parsed, err := mail.ParseAddress(email)
		if err != nil || parsed.Address != email {
			errs = append(errs, fmt.Errorf("invalid %s: expected a valid email address", EnvGravatarEmail))
		} else {
			emailHash = HashEmail(email)
		}
	}

	if len(errs) > 0 {
		return "", "", errors.Join(errs...)
	}
	return accessToken, emailHash, nil
}

func HashEmail(email string) string {
	normalized := strings.ToLower(strings.TrimSpace(email))
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}
