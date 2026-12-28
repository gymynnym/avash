package event

import (
	"math"
	"slices"
	"time"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

type MoonPhaseEvent struct {
	Allowed  []string
	Location *time.Location
}

func (e *MoonPhaseEvent) Name() string {
	return config.EventMoonPhase
}

func (e *MoonPhaseEvent) Match(now time.Time, avatarDir string) (MatchResult, bool, error) {
	loc := e.Location
	if loc == nil {
		loc = time.UTC
	}
	year, month, day := now.In(loc).Date()
	noon := time.Date(year, month, day, 12, 0, 0, 0, loc)
	key := moonPhaseAt(noon)
	if len(e.Allowed) > 0 && !slices.Contains(e.Allowed, key) {
		return MatchResult{}, false, nil
	}
	path, found, err := avatar.Resolve(avatarDir, e.Name(), key)
	if err != nil || !found {
		return MatchResult{}, false, err
	}
	return MatchResult{Event: e.Name(), Key: key, ImagePath: path}, true, nil
}

func moonPhaseAt(t time.Time) string {
	j2000 := time.Date(2000, time.January, 1, 12, 0, 0, 0, time.UTC)
	days := float64(t.Unix()-j2000.Unix()) / 86400
	elongation := lunarLongitude(days/36525) - solarLongitude(days)
	phases := config.ValidMoonPhases
	step := 360.0 / float64(len(phases))
	angle := math.Mod(elongation+step/2, 360)
	if angle < 0 {
		angle += 360
	}
	return phases[int(angle/step)]
}

func lunarLongitude(centuries float64) float64 {
	return 218.32 + 481267.883*centuries +
		6.29*sinDegrees(134.9+477198.85*centuries) -
		1.27*sinDegrees(259.2-413335.38*centuries) +
		0.66*sinDegrees(235.7+890534.23*centuries) +
		0.21*sinDegrees(269.9+954397.70*centuries) -
		0.19*sinDegrees(357.5+35999.05*centuries) -
		0.11*sinDegrees(186.6+966404.05*centuries)
}

func solarLongitude(days float64) float64 {
	anomaly := 357.529 + 0.98560028*days
	return 280.459 + 0.98564736*days + 1.915*sinDegrees(anomaly) + 0.020*sinDegrees(2*anomaly)
}

func sinDegrees(angle float64) float64 {
	return math.Sin(angle * math.Pi / 180)
}
