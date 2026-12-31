package provider

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"strings"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

const EnvDiscordBotToken = "DISCORD_BOT_TOKEN"

type DiscordAPI interface {
	UpdateAvatar(ctx context.Context, token, mimeType string, data []byte) (string, error)
}

type DiscordProvider struct {
	API DiscordAPI
}

func NewDiscordProvider(api DiscordAPI) *DiscordProvider {
	return &DiscordProvider{API: api}
}

func (p *DiscordProvider) Name() string {
	return config.TargetDiscord
}

func (p *DiscordProvider) IsConfigured(getenv func(string) string) bool {
	return strings.TrimSpace(getenv(EnvDiscordBotToken)) != ""
}

func (p *DiscordProvider) ValidateEnv(getenv func(string) string) error {
	_, err := parseDiscordEnv(getenv)
	return err
}

func parseDiscordEnv(getenv func(string) string) (string, error) {
	token := strings.TrimSpace(getenv(EnvDiscordBotToken))
	if token == "" {
		return "", fmt.Errorf("missing required environment variable %s (Discord bot token)", EnvDiscordBotToken)
	}
	if strings.ContainsAny(token, " \t\r\n") {
		return "", fmt.Errorf("invalid %s: provide the bot token without an authorization prefix or whitespace", EnvDiscordBotToken)
	}
	return token, nil
}

func (p *DiscordProvider) Sync(ctx context.Context, getenv func(string) string, img *avatar.Image) (SyncResult, error) {
	token, err := parseDiscordEnv(getenv)
	if err != nil {
		return SyncResult{}, err
	}
	payload, mimeType, err := prepareDiscordAvatar(img.Data)
	if err != nil {
		return SyncResult{}, fmt.Errorf("failed to prepare Discord avatar %q: %w", img.Path, err)
	}
	hash, err := p.API.UpdateAvatar(ctx, token, mimeType, payload)
	if err != nil {
		return SyncResult{}, err
	}
	return SyncResult{Provider: p.Name(), Status: StatusUploaded, ImageID: hash, Tag: img.Tag}, nil
}

func prepareDiscordAvatar(data []byte) ([]byte, string, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	switch format {
	case "png", "jpeg", "gif":
		return data, "image/" + format, nil
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, decoded); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), "image/png", nil
}
