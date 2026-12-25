package event

import (
	"context"
	"slices"
	"time"

	"github.com/gymynnym/avash/internal/api/openmeteo"
	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

type WeatherEvent struct {
	Lat      float64
	Lon      float64
	Timezone string
	Allowed  []string
	Provider WeatherProvider

	condition string
	fetched   bool
}

func (e *WeatherEvent) Name() string {
	return config.EventWeather
}

func (e *WeatherEvent) Fetch(ctx context.Context, _ time.Time) error {
	code, err := e.Provider.CurrentWeatherCode(ctx, e.Lat, e.Lon, e.Timezone)
	if err != nil {
		return err
	}
	condition, ok := openmeteo.MapWeatherCode(code)
	if ok {
		e.condition = condition
	}
	e.fetched = true
	return nil
}

func (e *WeatherEvent) Match(_ time.Time, avatarDir string) (MatchResult, bool, error) {
	if !e.fetched || e.condition == "" {
		return MatchResult{}, false, nil
	}
	if len(e.Allowed) > 0 && !slices.Contains(e.Allowed, e.condition) {
		return MatchResult{}, false, nil
	}
	path, found, err := avatar.Resolve(avatarDir, e.Name(), e.condition)
	if err != nil || !found {
		return MatchResult{}, false, err
	}
	return MatchResult{
		Event:     e.Name(),
		Key:       e.condition,
		ImagePath: path,
	}, true, nil
}
