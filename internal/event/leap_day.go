package event

import (
	"time"

	"github.com/gymynnym/avash/internal/config"
)

type LeapDayEvent struct {
	Allowed  []string
	Location *time.Location
}

func (e *LeapDayEvent) Name() string {
	return config.EventLeapDay
}

func (e *LeapDayEvent) Match(now time.Time, avatarDir string) (MatchResult, bool, error) {
	year, month, day := localTime(now, e.Location).Date()
	if month == time.February && day == 29 {
		return matchCalendarAvatar(avatarDir, e.Name(), e.Allowed, config.LeapDayKey, config.LeapYearKey)
	}
	if year%4 != 0 || (year%100 == 0 && year%400 != 0) {
		return MatchResult{}, false, nil
	}
	return matchCalendarAvatar(avatarDir, e.Name(), e.Allowed, config.LeapYearKey)
}
