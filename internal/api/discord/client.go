package discord

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const DefaultAPIBaseURL = "https://discord.com/api/v10"

type Client struct {
	HTTPClient *http.Client
	userAgent  string
}

func NewClient(version string) *Client {
	if version == "" {
		version = "dev"
	}
	return &Client{
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  "DiscordBot (https://github.com/gymynnym/avash, " + version + ")",
	}
}

func (c *Client) UpdateAvatar(ctx context.Context, token, mimeType string, data []byte) (string, error) {
	uri := "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
	body, err := json.Marshal(map[string]string{"avatar": uri})
	if err != nil {
		return "", fmt.Errorf("failed to encode Discord avatar: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, DefaultAPIBaseURL+"/users/@me", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create Discord avatar request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+token)
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send Discord avatar request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", apiError(resp)
	}

	var user struct {
		Avatar string `json:"avatar"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return "", fmt.Errorf("failed to decode Discord user: %w", err)
	}
	if user.Avatar == "" {
		return "", errors.New("received no avatar hash from Discord after upload")
	}
	return user.Avatar, nil
}

func apiError(resp *http.Response) error {
	var detail struct {
		Code       int     `json:"code"`
		Message    string  `json:"message"`
		RetryAfter float64 `json:"retry_after"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&detail)
	if resp.StatusCode == http.StatusTooManyRequests {
		if detail.RetryAfter <= 0 {
			detail.RetryAfter, _ = strconv.ParseFloat(resp.Header.Get("Retry-After"), 64)
		}
		if detail.RetryAfter > 0 {
			return fmt.Errorf("avatar update rate limited (HTTP 429), retry after %g seconds", detail.RetryAfter)
		}
	}
	if detail.Message == "" {
		detail.Message = http.StatusText(resp.StatusCode)
	}
	if detail.Code != 0 {
		return fmt.Errorf("avatar update failed (HTTP %d, Discord code %d): %s", resp.StatusCode, detail.Code, detail.Message)
	}
	return fmt.Errorf("avatar update failed (HTTP %d): %s", resp.StatusCode, detail.Message)
}
