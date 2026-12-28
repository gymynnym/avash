package event

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	holidayapi "github.com/gymynnym/avash/internal/api/holiday"
	"github.com/gymynnym/avash/internal/api/openmeteo"
	"github.com/gymynnym/avash/internal/config"
)

type MatchResult struct {
	Event     string
	Key       string
	ImagePath string
}

type Event interface {
	Name() string
	Match(now time.Time, avatarDir string) (MatchResult, bool, error)
}

type Fetcher interface {
	Fetch(ctx context.Context, now time.Time) error
}

type WeatherProvider interface {
	CurrentWeatherCode(ctx context.Context, lat, lon float64, timezone string) (int, error)
}

type HolidayProvider interface {
	PublicHolidays(ctx context.Context, year int, countryCode string) ([]holidayapi.PublicHoliday, error)
}

type Dependencies struct {
	Weather WeatherProvider
	Holiday HolidayProvider
}

type Engine struct {
	events []Event
}

func NewEngine(events []Event) *Engine {
	return &Engine{events: events}
}

func BuildEvents(cfg *config.Config, deps Dependencies) ([]Event, error) {
	if deps.Weather == nil {
		deps.Weather = openmeteo.NewClient()
	}
	if deps.Holiday == nil {
		deps.Holiday = holidayapi.NewClient()
	}

	var events []Event
	for _, name := range cfg.Event.Priority {
		if !cfg.IsEventEnabled(name) {
			continue
		}
		ev, err := buildEvent(name, cfg, deps)
		if err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	return events, nil
}

func buildEvent(name string, cfg *config.Config, deps Dependencies) (Event, error) {
	switch name {
	case config.EventWeather:
		tz := cfg.Timezone
		if tz == "" {
			tz = "UTC"
		}
		return &WeatherEvent{
			Lat:      *cfg.Event.Weather.Lat,
			Lon:      *cfg.Event.Weather.Lon,
			Timezone: tz,
			Allowed:  cfg.Event.Weather.Allowed,
			Provider: deps.Weather,
		}, nil
	case config.EventHoliday:
		loc, err := cfg.LocationFor(cfg.Event.Holiday.Timezone)
		if err != nil {
			return nil, err
		}
		return &HolidayEvent{
			Country:  cfg.Event.Holiday.Country,
			Allowed:  cfg.Event.Holiday.Allowed,
			Location: loc,
			Provider: deps.Holiday,
		}, nil
	case config.EventWeekday:
		loc, err := cfg.LocationFor(cfg.Event.Weekday.Timezone)
		if err != nil {
			return nil, err
		}
		return &WeekdayEvent{
			Allowed:  cfg.Event.Weekday.Allowed,
			Location: loc,
		}, nil
	case config.EventMonth:
		loc, err := cfg.LocationFor(cfg.Event.Month.Timezone)
		if err != nil {
			return nil, err
		}
		return &MonthEvent{
			Allowed:  cfg.Event.Month.Allowed,
			Location: loc,
		}, nil
	case config.EventLeapDay:
		loc, err := cfg.LocationFor(cfg.Event.LeapDay.Timezone)
		if err != nil {
			return nil, err
		}
		return &LeapDayEvent{
			Allowed:  cfg.Event.LeapDay.Allowed,
			Location: loc,
		}, nil
	case config.EventDate:
		loc, err := cfg.LocationFor(cfg.Event.Date.Timezone)
		if err != nil {
			return nil, err
		}
		return &DateEvent{
			Allowed:  cfg.Event.Date.Allowed,
			Location: loc,
		}, nil
	case config.EventSeason:
		loc, err := cfg.LocationFor(cfg.Event.Season.Timezone)
		if err != nil {
			return nil, err
		}
		return &SeasonEvent{
			Mode:     cfg.Event.Season.Mode,
			Allowed:  cfg.Event.Season.Allowed,
			Location: loc,
		}, nil
	case config.EventMoonPhase:
		loc, err := cfg.LocationFor(cfg.Event.MoonPhase.Timezone)
		if err != nil {
			return nil, err
		}
		return &MoonPhaseEvent{
			Allowed:  cfg.Event.MoonPhase.Allowed,
			Location: loc,
		}, nil
	case config.EventRandom:
		return &RandomEvent{
			Allowed: cfg.Event.Random.Allowed,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported event %q", name)
	}
}

func (e *Engine) Evaluate(ctx context.Context, now time.Time, avatarDir string) (MatchResult, bool, error) {
	if err := e.fetchAll(ctx, now); err != nil {
		return MatchResult{}, false, err
	}

	for _, ev := range e.events {
		result, matched, err := ev.Match(now, avatarDir)
		if err != nil {
			return MatchResult{}, false, fmt.Errorf("event %s evaluation failed: %w", ev.Name(), err)
		}
		if matched {
			return result, true, nil
		}
	}
	return MatchResult{}, false, nil
}

func (e *Engine) fetchAll(ctx context.Context, now time.Time) error {
	var fetchers []struct {
		name    string
		fetcher Fetcher
	}
	for _, ev := range e.events {
		if f, ok := ev.(Fetcher); ok {
			fetchers = append(fetchers, struct {
				name    string
				fetcher Fetcher
			}{name: ev.Name(), fetcher: f})
		}
	}
	if len(fetchers) == 0 {
		return nil
	}

	errs := make([]error, len(fetchers))
	var group sync.WaitGroup
	for i, item := range fetchers {
		group.Go(func() {
			if err := item.fetcher.Fetch(ctx, now); err != nil {
				errs[i] = fmt.Errorf("event %s fetch failed: %w", item.name, err)
			}
		})
	}
	group.Wait()
	return errors.Join(errs...)
}
