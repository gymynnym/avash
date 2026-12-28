package event

import (
	"time"

	"github.com/gymynnym/avash/internal/config"
)

type MonthEvent struct {
	Allowed  []string
	Location *time.Location
}

func (e *MonthEvent) Name() string {
	return config.EventMonth
}

func (e *MonthEvent) Match(now time.Time, avatarDir string) (MatchResult, bool, error) {
	month := localTime(now, e.Location).Month()
	key := config.ValidMonths[month-time.January]
	return matchCalendarAvatar(avatarDir, e.Name(), e.Allowed, key)
}
