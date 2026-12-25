package event

import (
	"context"
	"strings"
	"time"
	"unicode"

	holidayapi "github.com/gymynnym/avash/internal/api/holiday"
	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

type HolidayEvent struct {
	Country  string
	Allowed  []string
	Location *time.Location
	Provider HolidayProvider

	holidays []holidayapi.PublicHoliday
	fetched  bool
}

func (e *HolidayEvent) Name() string {
	return config.EventHoliday
}

func (e *HolidayEvent) Fetch(ctx context.Context, now time.Time) error {
	local := e.localTime(now)
	holidays, err := e.Provider.PublicHolidays(ctx, local.Year(), e.Country)
	if err != nil {
		return err
	}
	e.holidays = holidays
	e.fetched = true
	return nil
}

func (e *HolidayEvent) Match(now time.Time, avatarDir string) (MatchResult, bool, error) {
	if !e.fetched {
		return MatchResult{}, false, nil
	}
	today := e.localTime(now).Format("2006-01-02")

	var todays []holidayapi.PublicHoliday
	for _, h := range e.holidays {
		if h.Date == today {
			todays = append(todays, h)
		}
	}
	if len(todays) == 0 {
		return MatchResult{}, false, nil
	}

	if len(e.Allowed) > 0 {
		for _, allowedKey := range e.Allowed {
			for _, h := range todays {
				if matchesHoliday(allowedKey, h) {
					path, found, err := avatar.Resolve(avatarDir, e.Name(), allowedKey)
					if err != nil {
						return MatchResult{}, false, err
					}
					if found {
						return MatchResult{
							Event:     e.Name(),
							Key:       allowedKey,
							ImagePath: path,
						}, true, nil
					}
				}
			}
		}
		return MatchResult{}, false, nil
	}

	for _, h := range todays {
		for _, key := range candidateHolidayKeys(h) {
			path, found, err := avatar.Resolve(avatarDir, e.Name(), key)
			if err != nil {
				return MatchResult{}, false, err
			}
			if found {
				return MatchResult{
					Event:     e.Name(),
					Key:       key,
					ImagePath: path,
				}, true, nil
			}
		}
	}
	return MatchResult{}, false, nil
}

func (e *HolidayEvent) localTime(now time.Time) time.Time {
	if e.Location == nil {
		return now.UTC()
	}
	return now.In(e.Location)
}

func matchesHoliday(allowedKey string, h holidayapi.PublicHoliday) bool {
	target := slugify(allowedKey)
	if target == "" {
		return false
	}
	for _, candidate := range candidateHolidayKeys(h) {
		if candidate == target {
			return true
		}
	}
	return false
}

func candidateHolidayKeys(h holidayapi.PublicHoliday) []string {
	var keys []string
	add := func(raw string) {
		slug := slugify(raw)
		if slug == "" {
			return
		}
		keys = appendUnique(keys, slug)
		if trimmed, ok := strings.CutSuffix(slug, "-day"); ok && trimmed != "" {
			keys = appendUnique(keys, trimmed)
		}
	}
	add(h.Name)
	add(h.LocalName)
	return keys
}

func appendUnique(items []string, value string) []string {
	for _, item := range items {
		if item == value {
			return items
		}
	}
	return append(items, value)
}

func slugify(value string) string {
	var builder strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case r == '\'' || r == '\u2019':
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			builder.WriteRune(r)
			prevDash = false
		default:
			if builder.Len() > 0 && !prevDash {
				builder.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.TrimRight(builder.String(), "-")
}
