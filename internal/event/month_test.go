package event

import (
	"strings"
	"testing"
	"time"

	"github.com/gymynnym/avash/internal/config"
)

func TestMonthEvent(t *testing.T) {
	dir := t.TempDir()
	ev := &MonthEvent{}
	for month := time.January; month <= time.December; month++ {
		now := time.Date(2024, month, 1, 0, 0, 0, 0, time.UTC)
		key := strings.ToLower(now.Format("Jan"))
		path := writeAvatarFixture(t, dir, "month", key+".png")
		got, matched, err := ev.Match(now, dir)
		want := MatchResult{Event: "month", Key: key, ImagePath: path}
		if err != nil || !matched || got != want {
			t.Errorf("%s: wanted %+v, got %+v (matched=%v, err=%v)", month, want, got, matched, err)
		}
	}
}

func TestMonthLocalYearBoundary(t *testing.T) {
	cfg, err := config.Parse([]byte(`
timezone = "UTC"
[event]
priority = ["month", "weekday"]
[event.month]
allowed = [" JAN "]
timezone = " Asia/Seoul "
[event.weekday]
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
	writeAvatarFixture(t, dir, "month", "dec.png")
	sunday := writeAvatarFixture(t, dir, "weekday", "sun.png")
	midnight := time.Date(2023, time.December, 31, 15, 0, 0, 0, time.UTC)
	check := func(now time.Time, want string) {
		t.Helper()
		got, matched, err := engine.Evaluate(t.Context(), now, dir)
		if err != nil || !matched || got.ImagePath != want {
			t.Fatalf("wanted %q, got %+v (matched=%v, err=%v)", want, got, matched, err)
		}
	}
	check(midnight.Add(-time.Second), sunday)
	check(midnight, sunday)
	january := writeAvatarFixture(t, dir, "month", "jan.png")
	check(midnight, january)
}
