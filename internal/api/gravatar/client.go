package gravatar

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultAPIBaseURL   = "https://api.gravatar.com/v3"
	DefaultOAuthBaseURL = "https://public-api.wordpress.com/oauth2"
)

var DefaultOAuthScopes = []string{
	"auth",
	"gravatar-profile:read",
	"gravatar-profile:manage",
}

type Client struct {
	APIBaseURL   string
	OAuthBaseURL string
	HTTPClient   *http.Client
}

type Avatar struct {
	ImageID     string `json:"image_id"`
	ImageURL    string `json:"image_url"`
	Rating      string `json:"rating"`
	AltText     string `json:"alt_text"`
	Selected    bool   `json:"selected"`
	UpdatedDate string `json:"updated_date"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

func NewClient() *Client {
	return &Client{
		APIBaseURL:   DefaultAPIBaseURL,
		OAuthBaseURL: DefaultOAuthBaseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) apiBaseURL() string {
	base := strings.TrimRight(c.APIBaseURL, "/")
	if base == "" {
		return DefaultAPIBaseURL
	}
	return base
}

func (c *Client) oauthBaseURL() string {
	base := strings.TrimRight(c.OAuthBaseURL, "/")
	if base == "" {
		return DefaultOAuthBaseURL
	}
	return base
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient == nil {
		return http.DefaultClient
	}
	return c.HTTPClient
}

func (c *Client) ListAvatars(ctx context.Context, accessToken, emailHash string) ([]Avatar, error) {
	params := url.Values{}
	if emailHash != "" {
		params.Set("selected_email_hash", emailHash)
	}
	endpoint := c.apiBaseURL() + "/me/avatars"
	if encoded := params.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create list avatars request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("list avatars request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, apiError("list avatars", resp)
	}

	var avatars []Avatar
	if err := json.NewDecoder(resp.Body).Decode(&avatars); err != nil {
		return nil, fmt.Errorf("failed to decode avatars response: %w", err)
	}
	return avatars, nil
}

func (c *Client) UploadAvatar(ctx context.Context, accessToken, emailHash, filename string, data []byte, selectAvatar bool) (*Avatar, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", fmt.Sprintf(`form-data; name="image"; filename="%s"`, escapeQuotes(filename)))
	partHeader.Set("Content-Type", detectImageContentType(filename, data))
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		return nil, fmt.Errorf("failed to create multipart form field: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return nil, fmt.Errorf("failed to write avatar image bytes: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close multipart writer: %w", err)
	}

	params := url.Values{}
	if emailHash != "" {
		params.Set("selected_email_hash", emailHash)
	}
	params.Set("select_avatar", strconv.FormatBool(selectAvatar))

	endpoint := c.apiBaseURL() + "/me/avatars?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, fmt.Errorf("failed to create upload avatar request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload avatar request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, apiError("upload avatar", resp)
	}

	var uploaded Avatar
	if err := json.NewDecoder(resp.Body).Decode(&uploaded); err != nil {
		return nil, fmt.Errorf("failed to decode upload avatar response: %w", err)
	}
	return &uploaded, nil
}

func (c *Client) SelectAvatar(ctx context.Context, accessToken, imageID, emailHash string) error {
	payload, err := json.Marshal(struct {
		EmailHash string `json:"email_hash"`
	}{
		EmailHash: emailHash,
	})
	if err != nil {
		return fmt.Errorf("failed to encode select avatar payload: %w", err)
	}

	endpoint := fmt.Sprintf("%s/me/avatars/%s/email", c.apiBaseURL(), url.PathEscape(imageID))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create select avatar request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("select avatar request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return apiError("select avatar", resp)
	}
	return nil
}

func (c *Client) UpdateAvatarMetadata(ctx context.Context, accessToken, imageID, altText string) error {
	payload, err := json.Marshal(struct {
		AltText string `json:"alt_text"`
	}{
		AltText: altText,
	})
	if err != nil {
		return fmt.Errorf("failed to encode avatar metadata payload: %w", err)
	}

	endpoint := fmt.Sprintf("%s/me/avatars/%s", c.apiBaseURL(), url.PathEscape(imageID))
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create update avatar metadata request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("update avatar metadata request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return apiError("update avatar metadata", resp)
	}
	return nil
}

func (c *Client) AuthorizeURL(clientID, redirectURI, state string) string {
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	for i, scope := range DefaultOAuthScopes {
		params.Set(fmt.Sprintf("scope[%d]", i+1), scope)
	}
	if state != "" {
		params.Set("state", state)
	}
	return c.oauthBaseURL() + "/authorize?" + params.Encode()
}

func (c *Client) ExchangeCode(ctx context.Context, clientID, clientSecret, redirectURI, code string) (*TokenResponse, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("redirect_uri", redirectURI)
	form.Set("code", code)
	form.Set("grant_type", "authorization_code")

	endpoint := c.oauthBaseURL() + "/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token exchange request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("token exchange request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, apiError("token exchange", resp)
	}

	var token TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, fmt.Errorf("failed to decode token exchange response: %w", err)
	}
	if token.AccessToken == "" {
		return nil, fmt.Errorf("token exchange response did not contain access_token")
	}
	return &token, nil
}

func apiError(operation string, resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return fmt.Errorf("gravatar %s failed with status %d: %s", operation, resp.StatusCode, strings.TrimSpace(string(body)))
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, `\"`)

func escapeQuotes(s string) string {
	return quoteEscaper.Replace(s)
}

func detectImageContentType(filename string, data []byte) string {
	switch strings.ToLower(filepath.Ext(filename)) {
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
