package event

import (
	"slices"
	"time"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

type SeasonEvent struct {
	Mode     string
	Allowed  []string
	Location *time.Location
}

func (e *SeasonEvent) Name() string {
	return config.EventSeason
}

func (e *SeasonEvent) Match(now time.Time, avatarDir string) (MatchResult, bool, error) {
	loc := e.Location
	if loc == nil {
		loc = time.UTC
	}
	local := now.In(loc)

	mode := e.Mode
	if mode == "" {
		mode = config.SeasonModeAlways
	}
	if mode == config.SeasonModeChange && !isSeasonStartDate(local) {
		return MatchResult{}, false, nil
	}

	season := seasonForMonth(local.Month())
	if len(e.Allowed) > 0 && !slices.Contains(e.Allowed, season) {
		return MatchResult{}, false, nil
	}

	path, found, err := avatar.Resolve(avatarDir, e.Name(), season)
	if err != nil || !found {
		return MatchResult{}, false, err
	}
	return MatchResult{
		Event:     e.Name(),
		Key:       season,
		ImagePath: path,
	}, true, nil
}

func seasonForMonth(month time.Month) string {
	switch month {
	case time.March, time.April, time.May:
		return "spring"
	case time.June, time.July, time.August:
		return "summer"
	case time.September, time.October, time.November:
		return "autumn"
	default:
		return "winter"
	}
}

func isSeasonStartDate(t time.Time) bool {
	if t.Day() != 1 {
		return false
	}
	switch t.Month() {
	case time.March, time.June, time.September, time.December:
		return true
	default:
		return false
	}
}
