package openmeteo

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

func TestCurrentWeatherCode(t *testing.T) {
	client := &Client{
		BaseURL: "https://openmeteo.test",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path != "/v1/forecast" {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
				q := r.URL.Query()
				if q.Get("latitude") != "37.5665" || q.Get("longitude") != "126.978" || q.Get("current") != "weather_code" || q.Get("timezone") != "Asia/Seoul" {
					t.Errorf("unexpected query: %s", r.URL.RawQuery)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"current":{"weather_code":61}}`)),
				}, nil
			}),
		},
	}

	code, err := client.CurrentWeatherCode(context.Background(), 37.5665, 126.978, "Asia/Seoul")
	if err != nil {
		t.Fatalf("CurrentWeatherCode failed: %v", err)
	}
	if code != 61 {
		t.Fatalf("expected code 61, got %d", code)
	}
}

func TestMapWeatherCode(t *testing.T) {
	cases := []struct {
		code int
		want string
		ok   bool
	}{
		{0, "clear", true},
		{3, "cloudy", true},
		{45, "cloudy", true},
		{61, "rain", true},
		{95, "rain", true},
		{71, "snow", true},
		{86, "snow", true},
		{999, "", false},
	}
	for _, tc := range cases {
		got, ok := MapWeatherCode(tc.code)
		if got != tc.want || ok != tc.ok {
			t.Errorf("MapWeatherCode(%d) = (%q, %v), want (%q, %v)", tc.code, got, ok, tc.want, tc.ok)
		}
	}
}
