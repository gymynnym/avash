package event

import (
	"testing"
	"time"

	"github.com/gymynnym/avash/internal/config"
)

func TestLeapDayEvent(t *testing.T) {
	dir := t.TempDir()
	year := writeAvatarFixture(t, dir, "leap_day", "leap_year.png")
	day := writeAvatarFixture(t, dir, "leap_day", "leap_day.png")
	for _, tc := range []struct {
		date    string
		allowed []string
		want    string
	}{
		{"2023-02-28", nil, ""},
		{"2024-02-28", nil, year},
		{"2024-02-29", nil, day},
		{"2024-02-29", []string{"leap_year", "leap_day"}, day},
		{"2024-02-29", []string{"leap_year"}, year},
		{"2024-03-01", []string{"leap_day"}, ""},
		{"2024-12-31", nil, year},
		{"2000-01-01", nil, year},
		{"2100-01-01", nil, ""},
	} {
		now, err := time.Parse(time.DateOnly, tc.date)
		if err != nil {
			t.Fatal(err)
		}
		ev := &LeapDayEvent{Allowed: tc.allowed}
		got, matched, err := ev.Match(now, dir)
		if err != nil || matched != (tc.want != "") || got.ImagePath != tc.want {
			t.Errorf("%s allowed=%v: wanted %q, got %+v (matched=%v, err=%v)", tc.date, tc.allowed, tc.want, got, matched, err)
		}
	}
}

func TestLeapDayMissingAvatar(t *testing.T) {
	dir := t.TempDir()
	path := writeAvatarFixture(t, dir, "leap_day", "leap_year.png")
	ev := &LeapDayEvent{}
	got, matched, err := ev.Match(time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC), dir)
	want := MatchResult{Event: "leap_day", Key: "leap_year", ImagePath: path}
	if err != nil || !matched || got != want {
		t.Fatalf("wanted %+v, got %+v (matched=%v, err=%v)", want, got, matched, err)
	}
}

func TestLeapDayLocalMidnight(t *testing.T) {
	cfg, err := config.Parse([]byte(`
timezone = "UTC"
[event]
priority = ["leap_day", "month"]
[event.leap_day]
timezone = "Asia/Seoul"
allowed = [" LEAP_DAY "]
[event.month]
`))
	if err != nil {
		t.Fatal(err)
	}
	events, err := BuildEvents(cfg, Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(events)
	dir := t.TempDir()
	writeAvatarFixture(t, dir, "leap_day", "leap_year.png")
	day := writeAvatarFixture(t, dir, "leap_day", "leap_day.png")
	feb := writeAvatarFixture(t, dir, "month", "feb.png")
	start := time.Date(2024, time.February, 28, 15, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)
	for _, tc := range []struct {
		now  time.Time
		want string
	}{
		{start.Add(-time.Second), feb},
		{start, day},
		{end.Add(-time.Second), day},
		{end, feb},
	} {
		got, matched, err := engine.Evaluate(t.Context(), tc.now, dir)
		if err != nil || !matched || got.ImagePath != tc.want {
			t.Errorf("%v: wanted %q, got %+v (matched=%v, err=%v)", tc.now, tc.want, got, matched, err)
		}
	}
}
