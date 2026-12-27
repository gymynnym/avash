package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"
)

const DefaultAPIBaseURL = "https://slack.com/api"

type Client struct {
	APIBaseURL string
	HTTPClient *http.Client
}

type SetPhotoProfile struct {
	AvatarHash string `json:"avatar_hash"`
}

type setPhotoResponse struct {
	OK       bool            `json:"ok"`
	Error    string          `json:"error"`
	Needed   string          `json:"needed"`
	Provided string          `json:"provided"`
	Profile  SetPhotoProfile `json:"profile"`
}

func NewClient() *Client {
	return &Client{
		APIBaseURL: DefaultAPIBaseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) apiBaseURL() string {
	base := strings.TrimRight(strings.TrimSpace(c.APIBaseURL), "/")
	if base == "" {
		return DefaultAPIBaseURL
	}
	return base
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient == nil {
		return http.DefaultClient
	}
	return c.HTTPClient
}

func (c *Client) SetPhoto(ctx context.Context, userToken, filename, contentType string, data []byte) (*SetPhotoProfile, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", fmt.Sprintf(`form-data; name="image"; filename="%s"`, escapeQuotes(filename)))
	if contentType != "" {
		partHeader.Set("Content-Type", contentType)
	}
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

	endpoint := c.apiBaseURL() + "/users.setPhoto"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, fmt.Errorf("failed to create users.setPhoto request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+userToken)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("slack users.setPhoto request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, apiError("users.setPhoto", resp)
	}

	var decoded setPhotoResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("failed to decode users.setPhoto response: %w", err)
	}
	if !decoded.OK {
		errCode := strings.TrimSpace(decoded.Error)
		if errCode == "" {
			errCode = "unknown_error"
		}
		if needed := strings.TrimSpace(decoded.Needed); needed != "" {
			return nil, fmt.Errorf("slack users.setPhoto failed: %s (needed: %s)", errCode, needed)
		}
		return nil, fmt.Errorf("slack users.setPhoto failed: %s", errCode)
	}

	return &decoded.Profile, nil
}

func apiError(operation string, resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return fmt.Errorf("slack %s failed with status %d: %s", operation, resp.StatusCode, strings.TrimSpace(string(body)))
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, `\"`)

func escapeQuotes(s string) string {
	return quoteEscaper.Replace(s)
}
