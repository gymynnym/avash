package holiday

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestPublicHolidays(t *testing.T) {
	client := &Client{
		BaseURL: "https://holiday.test",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				switch r.URL.Path {
				case "/api/v3/PublicHolidays/2026/US":
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(`[{"date":"2026-12-25","localName":"Christmas Day","name":"Christmas Day","countryCode":"US","global":true,"types":["Public"]}]`)),
					}, nil
				case "/api/v3/PublicHolidays/2026/XX":
					return &http.Response{
						StatusCode: http.StatusNoContent,
						Body:       http.NoBody,
					}, nil
				default:
					return &http.Response{
						StatusCode: http.StatusNotFound,
						Body:       io.NopCloser(strings.NewReader("not found")),
					}, nil
				}
			}),
		},
	}

	holidays, err := client.PublicHolidays(context.Background(), 2026, "us")
	if err != nil {
		t.Fatalf("PublicHolidays failed: %v", err)
	}
	if len(holidays) != 1 || holidays[0].Name != "Christmas Day" {
		t.Fatalf("unexpected holidays: %+v", holidays)
	}

	empty, err := client.PublicHolidays(context.Background(), 2026, "XX")
	if err != nil {
		t.Fatalf("expected 204 to succeed, got %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected empty slice for 204, got %+v", empty)
	}
}
