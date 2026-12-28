package event

import (
	"slices"
	"time"

	"github.com/gymynnym/avash/internal/avatar"
)

func localTime(now time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	return now.In(loc)
}

func matchCalendarAvatar(avatarDir, name string, allowed []string, candidates ...string) (MatchResult, bool, error) {
	for _, key := range candidates {
		if len(allowed) > 0 && !slices.Contains(allowed, key) {
			continue
		}
		path, found, err := avatar.Resolve(avatarDir, name, key)
		if err != nil {
			return MatchResult{}, false, err
		}
		if found {
			return MatchResult{Event: name, Key: key, ImagePath: path}, true, nil
		}
	}
	return MatchResult{}, false, nil
}
