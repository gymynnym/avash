package event

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	holidayapi "github.com/gymynnym/avash/internal/api/holiday"
	"github.com/gymynnym/avash/internal/config"
)

type stubWeatherProvider struct {
	code    int
	err     error
	onFetch func()
}

func (s *stubWeatherProvider) CurrentWeatherCode(_ context.Context, _, _ float64, _ string) (int, error) {
	if s.onFetch != nil {
		s.onFetch()
	}
	return s.code, s.err
}

type stubHolidayProvider struct {
	holidays []holidayapi.PublicHoliday
	err      error
	onFetch  func()
}

func (s *stubHolidayProvider) PublicHolidays(_ context.Context, _ int, _ string) ([]holidayapi.PublicHoliday, error) {
	if s.onFetch != nil {
		s.onFetch()
	}
	return s.holidays, s.err
}

func writeAvatarFixture(t *testing.T, root, ev, name string) string {
	t.Helper()
	path := filepath.Join(root, ev, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("img-"+ev+"-"+name), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestEngineConcurrentFetchAndPriority(t *testing.T) {
	avatarDir := t.TempDir()
	holidayPath := writeAvatarFixture(t, avatarDir, "holiday", "christmas.png")
	writeAvatarFixture(t, avatarDir, "weather", "rain.png")

	weatherStarted := make(chan struct{})
	holidayStarted := make(chan struct{})
	release := make(chan struct{})

	weatherProvider := &stubWeatherProvider{
		code: 61,
		onFetch: func() {
			close(weatherStarted)
			<-release
		},
	}
	holidayProvider := &stubHolidayProvider{
		holidays: []holidayapi.PublicHoliday{
			{Date: "2026-12-25", Name: "Christmas Day", LocalName: "Christmas Day"},
		},
		onFetch: func() {
			close(holidayStarted)
			<-release
		},
	}

	cfg, err := config.Parse([]byte(`
timezone = "UTC"

[event]
priority = ["holiday", "weather"]

[event.weather]
lat = 37.5665
lon = 126.9780
allowed = ["rain"]

[event.holiday]
country = "US"
allowed = ["christmas"]
`))
	if err != nil {
		t.Fatal(err)
	}

	events, err := BuildEvents(cfg, Dependencies{
		Weather: weatherProvider,
		Holiday: holidayProvider,
	})
	if err != nil {
		t.Fatal(err)
	}

	engine := NewEngine(events)
	done := make(chan struct{})
	var (
		res     MatchResult
		matched bool
		evalErr error
	)
	now := time.Date(2026, time.December, 25, 10, 0, 0, 0, time.UTC)
	go func() {
		res, matched, evalErr = engine.Evaluate(context.Background(), now, avatarDir)
		close(done)
	}()

	select {
	case <-weatherStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("weather fetch did not start concurrently")
	}
	select {
	case <-holidayStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("holiday fetch did not start concurrently")
	}
	close(release)
	<-done

	if evalErr != nil {
		t.Fatalf("Evaluate failed: %v", evalErr)
	}
	if !matched {
		t.Fatal("expected match")
	}
	if res.Event != config.EventHoliday || res.Key != "christmas" || res.ImagePath != holidayPath {
		t.Fatalf("unexpected match: %+v", res)
	}
}

func TestDateWeekdaySeasonAndRandomEvents(t *testing.T) {
	avatarDir := t.TempDir()
	dateExact := writeAvatarFixture(t, avatarDir, "date", "2026-12-25.png")
	dateRecurring := writeAvatarFixture(t, avatarDir, "date", "12-25.png")
	monPath := writeAvatarFixture(t, avatarDir, "weekday", "mon.png")
	springPath := writeAvatarFixture(t, avatarDir, "season", "spring.png")
	randPath := writeAvatarFixture(t, avatarDir, "random", "beta.png")
	writeAvatarFixture(t, avatarDir, "random", "alpha.png")

	t.Run("date prefers exact YYYY-MM-DD over recurring MM-DD", func(t *testing.T) {
		ev := &DateEvent{Allowed: []string{"12-25", "2026-12-25"}, Location: time.UTC}
		res, matched, err := ev.Match(time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC), avatarDir)
		if err != nil || !matched || res.ImagePath != dateExact {
			t.Fatalf("expected exact date match %q, got %+v (matched=%v, err=%v)", dateExact, res, matched, err)
		}

		res, matched, err = ev.Match(time.Date(2027, time.December, 25, 0, 0, 0, 0, time.UTC), avatarDir)
		if err != nil || !matched || res.ImagePath != dateRecurring {
			t.Fatalf("expected recurring date match %q, got %+v (matched=%v, err=%v)", dateRecurring, res, matched, err)
		}
	})

	t.Run("weekday respects timezone", func(t *testing.T) {
		seoul, err := time.LoadLocation("Asia/Seoul")
		if err != nil {
			t.Fatal(err)
		}
		ev := &WeekdayEvent{Allowed: []string{"mon"}, Location: seoul}
		// Sunday 16:00 UTC is Monday 01:00 in Asia/Seoul.
		sundayUTC := time.Date(2026, time.December, 27, 16, 0, 0, 0, time.UTC)
		res, matched, err := ev.Match(sundayUTC, avatarDir)
		if err != nil || !matched || res.ImagePath != monPath {
			t.Fatalf("expected Monday match in Asia/Seoul, got %+v (matched=%v, err=%v)", res, matched, err)
		}
	})

	t.Run("season change mode matches only season start dates", func(t *testing.T) {
		ev := &SeasonEvent{Mode: config.SeasonModeChange, Location: time.UTC}
		res, matched, err := ev.Match(time.Date(2026, time.March, 1, 9, 0, 0, 0, time.UTC), avatarDir)
		if err != nil || !matched || res.ImagePath != springPath {
			t.Fatalf("expected spring match on March 1, got %+v (matched=%v, err=%v)", res, matched, err)
		}
		_, matched, err = ev.Match(time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC), avatarDir)
		if err != nil || matched {
			t.Fatalf("expected no match on March 2 in change mode, got matched=%v err=%v", matched, err)
		}
	})

	t.Run("random discovers directory entries when allowed is empty", func(t *testing.T) {
		ev := &RandomEvent{
			RandIntn: func(n int) (int, error) {
				if n != 2 {
					t.Errorf("expected 2 candidates, got %d", n)
				}
				return 1, nil
			},
		}
		res, matched, err := ev.Match(time.Now(), avatarDir)
		if err != nil || !matched || res.ImagePath != randPath || res.Key != "beta" {
			t.Fatalf("expected beta random match, got %+v (matched=%v, err=%v)", res, matched, err)
		}
	})
}
