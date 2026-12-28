package event

import (
	"time"

	"github.com/gymynnym/avash/internal/config"
)

type WeekdayEvent struct {
	Allowed  []string
	Location *time.Location
}

func (e *WeekdayEvent) Name() string {
	return config.EventWeekday
}

func (e *WeekdayEvent) Match(now time.Time, avatarDir string) (MatchResult, bool, error) {
	key := config.ValidWeekdays[localTime(now, e.Location).Weekday()]
	return matchCalendarAvatar(avatarDir, e.Name(), e.Allowed, key)
}
