package bluesky

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultServiceURL = "https://bsky.social"
	ProfileCollection = "app.bsky.actor.profile"
	ProfileRecordKey  = "self"
)

type Client struct {
	ServiceURL string
	HTTPClient *http.Client
}

type Session struct {
	DID       string
	Handle    string
	AccessJWT string
	PDSURL    string
}

type BlobRef struct {
	Link string `json:"$link"`
}

type Blob struct {
	Type     string  `json:"$type"`
	Ref      BlobRef `json:"ref"`
	MimeType string  `json:"mimeType"`
	Size     int64   `json:"size"`
}

type ProfileRecord struct {
	CID   string
	Value map[string]any
}

type createSessionResponse struct {
	DID       string `json:"did"`
	Handle    string `json:"handle"`
	AccessJWT string `json:"accessJwt"`
	DIDDoc    struct {
		Service []struct {
			ID              string `json:"id"`
			Type            string `json:"type"`
			ServiceEndpoint string `json:"serviceEndpoint"`
		} `json:"service"`
	} `json:"didDoc"`
}

type getRecordResponse struct {
	URI   string         `json:"uri"`
	CID   string         `json:"cid"`
	Value map[string]any `json:"value"`
}

type uploadBlobResponse struct {
	Blob Blob `json:"blob"`
}

type xrpcErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func NewClient() *Client {
	return &Client{
		ServiceURL: DefaultServiceURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) resolveBaseURL(serviceURL string) string {
	base := strings.TrimRight(strings.TrimSpace(serviceURL), "/")
	if base != "" {
		return base
	}
	base = strings.TrimRight(strings.TrimSpace(c.ServiceURL), "/")
	if base != "" {
		return base
	}
	return DefaultServiceURL
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient == nil {
		return http.DefaultClient
	}
	return c.HTTPClient
}

func (c *Client) CreateSession(ctx context.Context, serviceURL, identifier, appPassword string) (*Session, error) {
	base := c.resolveBaseURL(serviceURL)
	payload, err := json.Marshal(struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}{
		Identifier: identifier,
		Password:   appPassword,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to encode createSession payload: %w", err)
	}

	endpoint := base + "/xrpc/com.atproto.server.createSession"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create createSession request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("bluesky createSession request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, apiError("createSession", resp)
	}

	var decoded createSessionResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("failed to decode createSession response: %w", err)
	}
	if decoded.DID == "" || decoded.AccessJWT == "" {
		return nil, fmt.Errorf("bluesky createSession response missing did or accessJwt")
	}

	pdsURL := base
	for _, svc := range decoded.DIDDoc.Service {
		if svc.ID == "#atproto_pds" || svc.Type == "AtprotoPersonalDataServer" {
			if candidate := strings.TrimRight(strings.TrimSpace(svc.ServiceEndpoint), "/"); isHTTPURL(candidate) {
				pdsURL = candidate
				break
			}
		}
	}

	return &Session{
		DID:       decoded.DID,
		Handle:    decoded.Handle,
		AccessJWT: decoded.AccessJWT,
		PDSURL:    pdsURL,
	}, nil
}

func (c *Client) GetProfileRecord(ctx context.Context, session *Session) (*ProfileRecord, error) {
	base := c.resolveBaseURL(session.PDSURL)
	params := url.Values{}
	params.Set("repo", session.DID)
	params.Set("collection", ProfileCollection)
	params.Set("rkey", ProfileRecordKey)

	endpoint := base + "/xrpc/com.atproto.repo.getRecord?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create getRecord request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+session.AccessJWT)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("bluesky getRecord request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode == http.StatusBadRequest {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		var apiErr xrpcErrorResponse
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Error == "RecordNotFound" {
			return nil, nil
		}
		return nil, fmt.Errorf("bluesky getRecord failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if resp.StatusCode != http.StatusOK {
		return nil, apiError("getRecord", resp)
	}

	var decoded getRecordResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("failed to decode getRecord response: %w", err)
	}
	return &ProfileRecord{
		CID:   decoded.CID,
		Value: decoded.Value,
	}, nil
}

func (c *Client) UploadBlob(ctx context.Context, session *Session, mimeType string, data []byte) (*Blob, error) {
	base := c.resolveBaseURL(session.PDSURL)
	endpoint := base + "/xrpc/com.atproto.repo.uploadBlob"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create uploadBlob request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+session.AccessJWT)
	req.Header.Set("Content-Type", mimeType)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("bluesky uploadBlob request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, apiError("uploadBlob", resp)
	}

	var decoded uploadBlobResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("failed to decode uploadBlob response: %w", err)
	}
	if decoded.Blob.Ref.Link == "" {
		return nil, fmt.Errorf("bluesky uploadBlob response missing blob ref link")
	}
	return &decoded.Blob, nil
}

func (c *Client) PutProfileRecord(ctx context.Context, session *Session, record map[string]any, swapRecord string) error {
	base := c.resolveBaseURL(session.PDSURL)
	payloadBody := struct {
		Repo       string         `json:"repo"`
		Collection string         `json:"collection"`
		RecordKey  string         `json:"rkey"`
		Record     map[string]any `json:"record"`
		SwapRecord string         `json:"swapRecord,omitempty"`
	}{
		Repo:       session.DID,
		Collection: ProfileCollection,
		RecordKey:  ProfileRecordKey,
		Record:     record,
		SwapRecord: swapRecord,
	}

	payload, err := json.Marshal(payloadBody)
	if err != nil {
		return fmt.Errorf("failed to encode putRecord payload: %w", err)
	}

	endpoint := base + "/xrpc/com.atproto.repo.putRecord"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create putRecord request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+session.AccessJWT)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("bluesky putRecord request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return apiError("putRecord", resp)
	}
	return nil
}

func apiError(operation string, resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return fmt.Errorf("bluesky %s failed with status %d: %s", operation, resp.StatusCode, strings.TrimSpace(string(body)))
}

func isHTTPURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "https" || parsed.Scheme == "http"
}
