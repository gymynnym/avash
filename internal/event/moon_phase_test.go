package event

import (
	"testing"
	"time"

	"github.com/gymynnym/avash/internal/config"
)

func TestMoonPhaseCycle(t *testing.T) {
	dir := t.TempDir()
	ev := &MoonPhaseEvent{}
	for _, tc := range []struct {
		date string
		key  string
	}{
		{"1999-12-22", "full_moon"},
		{"2024-04-08", "new_moon"},
		{"2024-04-12", "waxing_crescent"},
		{"2024-04-15", "first_quarter"},
		{"2024-04-20", "waxing_gibbous"},
		{"2024-04-23", "full_moon"},
		{"2024-04-28", "waning_gibbous"},
		{"2024-05-01", "last_quarter"},
		{"2024-05-05", "waning_crescent"},
		{"2024-05-08", "new_moon"},
	} {
		t.Run(tc.date, func(t *testing.T) {
			now, err := time.Parse(time.DateOnly, tc.date)
			if err != nil {
				t.Fatal(err)
			}
			path := writeAvatarFixture(t, dir, "moon_phase", tc.key+".png")
			got, matched, err := ev.Match(now, dir)
			want := MatchResult{Event: "moon_phase", Key: tc.key, ImagePath: path}
			if err != nil || !matched || got != want {
				t.Fatalf("wanted %+v, got %+v (matched=%v, err=%v)", want, got, matched, err)
			}
		})
	}
}

func TestMoonPhaseLocalNoonAndPriority(t *testing.T) {
	dir := t.TempDir()
	newMoon := writeAvatarFixture(t, dir, "moon_phase", "new_moon.png")
	crescent := writeAvatarFixture(t, dir, "moon_phase", "waxing_crescent.png")
	fallback := writeAvatarFixture(t, dir, "random", "fallback.png")
	const base = `
timezone = "Asia/Seoul"
[event]
priority = ["moon_phase", "random"]
[event.random]
[event.moon_phase]
`
	for _, tc := range []struct {
		name    string
		options string
		utc     string
		want    string
	}{
		{"start of local day", "", "2024-04-09T15:00:00Z", newMoon},
		{"end of local day", "", "2024-04-10T14:59:59Z", newMoon},
		{"next local day", "", "2024-04-10T15:00:00Z", crescent},
		{"timezone override", `timezone = "UTC"`, "2024-04-10T14:59:59Z", crescent},
		{"filtered", `allowed = ["full_moon"]`, "2024-04-10T14:59:59Z", fallback},
		{"missing avatar", "", "2024-04-23T00:00:00Z", fallback},
		{"disabled", "enabled = false", "2024-04-10T14:59:59Z", fallback},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := config.Parse([]byte(base + tc.options))
			if err != nil {
				t.Fatal(err)
			}
			events, err := BuildEvents(cfg, Dependencies{})
			if err != nil {
				t.Fatal(err)
			}
			now, err := time.Parse(time.RFC3339, tc.utc)
			if err != nil {
				t.Fatal(err)
			}
			got, matched, err := NewEngine(events).Evaluate(t.Context(), now, dir)
			if err != nil || !matched || got.ImagePath != tc.want {
				t.Fatalf("wanted %q, got %+v (matched=%v, err=%v)", tc.want, got, matched, err)
			}
		})
	}
}
