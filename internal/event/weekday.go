package event

import (
	"slices"
	"time"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

var weekdayKeys = [...]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

type WeekdayEvent struct {
	Allowed  []string
	Location *time.Location
}

func (e *WeekdayEvent) Name() string {
	return config.EventWeekday
}

func (e *WeekdayEvent) Match(now time.Time, avatarDir string) (MatchResult, bool, error) {
	loc := e.Location
	if loc == nil {
		loc = time.UTC
	}
	key := weekdayKeys[now.In(loc).Weekday()]
	if len(e.Allowed) > 0 && !slices.Contains(e.Allowed, key) {
		return MatchResult{}, false, nil
	}
	path, found, err := avatar.Resolve(avatarDir, e.Name(), key)
	if err != nil || !found {
		return MatchResult{}, false, err
	}
	return MatchResult{
		Event:     e.Name(),
		Key:       key,
		ImagePath: path,
	}, true, nil
}
