package event

import (
	"slices"
	"time"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

type DateEvent struct {
	Allowed  []string
	Location *time.Location
}

func (e *DateEvent) Name() string {
	return config.EventDate
}

func (e *DateEvent) Match(now time.Time, avatarDir string) (MatchResult, bool, error) {
	loc := e.Location
	if loc == nil {
		loc = time.UTC
	}
	local := now.In(loc)
	candidates := []string{
		local.Format("2006-01-02"),
		local.Format("01-02"),
	}
	for _, key := range candidates {
		if !slices.Contains(e.Allowed, key) {
			continue
		}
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
	return MatchResult{}, false, nil
}
