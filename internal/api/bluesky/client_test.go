package bluesky

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestClientSessionAndProfileFlow(t *testing.T) {
	t.Run("CreateSession resolves PDS endpoint from didDoc", func(t *testing.T) {
		client := &Client{
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Method != http.MethodPost || req.URL.String() != "https://bsky.social/xrpc/com.atproto.server.createSession" {
						t.Fatalf("unexpected request: %s %s", req.Method, req.URL.String())
					}
					var body map[string]string
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						t.Fatal(err)
					}
					if body["identifier"] != "alice.bsky.social" || body["password"] != "app-pass" {
						t.Fatalf("unexpected createSession payload: %+v", body)
					}
					return jsonResponse(http.StatusOK, `{
						"did": "did:plc:alice123",
						"handle": "alice.bsky.social",
						"accessJwt": "jwt-token",
						"didDoc": {
							"service": [{
								"id": "#atproto_pds",
								"type": "AtprotoPersonalDataServer",
								"serviceEndpoint": "https://morel.us-east.host.bsky.network/"
							}]
						}
					}`), nil
				}),
			},
		}

		session, err := client.CreateSession(context.Background(), "", "alice.bsky.social", "app-pass")
		if err != nil {
			t.Fatalf("CreateSession failed: %v", err)
		}
		if session.DID != "did:plc:alice123" || session.AccessJWT != "jwt-token" {
			t.Fatalf("unexpected session: %+v", session)
		}
		if session.PDSURL != "https://morel.us-east.host.bsky.network" {
			t.Fatalf("expected resolved PDS URL, got %q", session.PDSURL)
		}
	})

	t.Run("GetProfileRecord handles RecordNotFound and existing record", func(t *testing.T) {
		session := &Session{
			DID:       "did:plc:alice123",
			AccessJWT: "jwt-token",
			PDSURL:    "https://pds.example",
		}

		notFoundClient := &Client{
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Header.Get("Authorization") != "Bearer jwt-token" {
						t.Fatalf("missing bearer token: %q", req.Header.Get("Authorization"))
					}
					if req.URL.Query().Get("repo") != "did:plc:alice123" ||
						req.URL.Query().Get("collection") != ProfileCollection ||
						req.URL.Query().Get("rkey") != ProfileRecordKey {
						t.Fatalf("unexpected query params: %s", req.URL.RawQuery)
					}
					return jsonResponse(http.StatusBadRequest, `{"error":"RecordNotFound","message":"Could not locate record"}`), nil
				}),
			},
		}
		rec, err := notFoundClient.GetProfileRecord(context.Background(), session)
		if err != nil || rec != nil {
			t.Fatalf("expected nil record for RecordNotFound, got rec=%+v err=%v", rec, err)
		}

		okClient := &Client{
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return jsonResponse(http.StatusOK, `{
						"uri": "at://did:plc:alice123/app.bsky.actor.profile/self",
						"cid": "bafyreicid123",
						"value": {
							"$type": "app.bsky.actor.profile",
							"displayName": "Alice"
						}
					}`), nil
				}),
			},
		}
		rec, err = okClient.GetProfileRecord(context.Background(), session)
		if err != nil {
			t.Fatalf("GetProfileRecord failed: %v", err)
		}
		if rec == nil || rec.CID != "bafyreicid123" || rec.Value["displayName"] != "Alice" {
			t.Fatalf("unexpected profile record: %+v", rec)
		}
	})

	t.Run("UploadBlob and PutProfileRecord send expected requests", func(t *testing.T) {
		session := &Session{
			DID:       "did:plc:alice123",
			AccessJWT: "jwt-token",
			PDSURL:    "https://pds.example",
		}
		client := &Client{
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Header.Get("Authorization") != "Bearer jwt-token" {
						t.Fatalf("missing bearer token")
					}
					switch req.URL.Path {
					case "/xrpc/com.atproto.repo.uploadBlob":
						if req.Header.Get("Content-Type") != "image/png" {
							t.Fatalf("expected image/png content type, got %q", req.Header.Get("Content-Type"))
						}
						raw, err := io.ReadAll(req.Body)
						if err != nil || string(raw) != "png-bytes" {
							t.Fatalf("unexpected blob body: %q, err=%v", string(raw), err)
						}
						return jsonResponse(http.StatusOK, `{
							"blob": {
								"$type": "blob",
								"ref": {"$link": "bafkreiexamplecid"},
								"mimeType": "image/png",
								"size": 9
							}
						}`), nil
					case "/xrpc/com.atproto.repo.putRecord":
						var body map[string]any
						if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
							t.Fatal(err)
						}
						if body["repo"] != "did:plc:alice123" ||
							body["collection"] != ProfileCollection ||
							body["rkey"] != ProfileRecordKey ||
							body["swapRecord"] != "bafyreicid123" {
							t.Fatalf("unexpected putRecord body: %+v", body)
						}
						return jsonResponse(http.StatusOK, `{"uri":"at://did:plc:alice123/app.bsky.actor.profile/self","cid":"bafyreinext"}`), nil
					default:
						t.Fatalf("unexpected path: %s", req.URL.Path)
						return nil, nil
					}
				}),
			},
		}

		blob, err := client.UploadBlob(context.Background(), session, "image/png", []byte("png-bytes"))
		if err != nil {
			t.Fatalf("UploadBlob failed: %v", err)
		}
		if blob.Ref.Link != "bafkreiexamplecid" || blob.MimeType != "image/png" || blob.Size != 9 {
			t.Fatalf("unexpected blob: %+v", blob)
		}

		err = client.PutProfileRecord(context.Background(), session, map[string]any{
			"$type":  ProfileCollection,
			"avatar": blob,
		}, "bafyreicid123")
		if err != nil {
			t.Fatalf("PutProfileRecord failed: %v", err)
		}
	})
}
