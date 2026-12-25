package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.open-meteo.com"

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

type forecastResponse struct {
	Current *struct {
		WeatherCode *int `json:"weather_code"`
	} `json:"current"`
}

func NewClient() *Client {
	return &Client{
		BaseURL: DefaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) CurrentWeatherCode(ctx context.Context, lat, lon float64, timezone string) (int, error) {
	baseURL := strings.TrimRight(c.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	params := url.Values{}
	params.Set("latitude", strconv.FormatFloat(lat, 'f', -1, 64))
	params.Set("longitude", strconv.FormatFloat(lon, 'f', -1, 64))
	params.Set("current", "weather_code")
	if timezone != "" {
		params.Set("timezone", timezone)
	}

	endpoint := baseURL + "/v1/forecast?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create open-meteo request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("open-meteo request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return 0, fmt.Errorf("open-meteo API returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var payload forecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, fmt.Errorf("failed to decode open-meteo response: %w", err)
	}
	if payload.Current == nil || payload.Current.WeatherCode == nil {
		return 0, fmt.Errorf("open-meteo response is missing current.weather_code")
	}
	return *payload.Current.WeatherCode, nil
}

func MapWeatherCode(code int) (string, bool) {
	switch code {
	case 0, 1:
		return "clear", true
	case 2, 3, 45, 48:
		return "cloudy", true
	case 51, 53, 55, 56, 57, 61, 63, 65, 66, 67, 80, 81, 82, 95, 96, 97, 99:
		return "rain", true
	case 71, 73, 75, 77, 85, 86:
		return "snow", true
	default:
		return "", false
	}
}
