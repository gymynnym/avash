package config

import (
	"slices"
	"strings"
	"testing"
)

func TestParseValidConfigAndImplicitEnabledFlags(t *testing.T) {
	input := `
timezone = "Asia/Seoul"
default_avatar = "default.png"
targets = ["Gravatar", "Bluesky", "Slack", "Discord"]

[generate]
base = "base.png"
overlay_dir = "./overlays"

[event]
priority = ["weather", "holiday", "date", "weekday", "season", "moon_phase", "random"]

[event.weather]
lat = 37.5665
lon = 126.9780
allowed = ["Rain", "SNOW"]

[event.holiday]
country = "us"
allowed = ["Christmas"]
enabled = false

[event.date]
allowed = ["2026-12-25", "02-29"]

[event.season]
mode = "change"
allowed = ["spring", "winter"]

[event.moon_phase]
allowed = [" Full_Moon "]
timezone = " UTC "
`
	cfg, err := Parse([]byte(input))
	if err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}

	if cfg.DefaultAvatar != "default.png" {
		t.Errorf("expected default_avatar default.png, got %q", cfg.DefaultAvatar)
	}
	wantTargets := []string{TargetGravatar, TargetBluesky, TargetSlack, TargetDiscord}
	if !cfg.HasTargets() || !slices.Equal(cfg.Targets, wantTargets) {
		t.Errorf("expected normalized targets %v, got defined=%v targets=%v", wantTargets, cfg.HasTargets(), cfg.Targets)
	}
	if cfg.Generate.Base != "base.png" || cfg.Generate.OverlayDir != "./overlays" {
		t.Errorf("unexpected generate config: %+v", cfg.Generate)
	}
	if !cfg.IsEventEnabled(EventWeather) {
		t.Error("expected weather event to default to enabled when declared")
	}
	if cfg.IsEventEnabled(EventHoliday) {
		t.Error("expected holiday event to be disabled when enabled = false")
	}
	if cfg.IsEventEnabled(EventWeekday) {
		t.Error("expected undeclared weekday event to be disabled")
	}
	if !cfg.IsEventEnabled(EventDate) {
		t.Error("expected date event to default to enabled when declared")
	}
	if !cfg.IsEventEnabled(EventSeason) {
		t.Error("expected season event to default to enabled when declared")
	}
	moon := cfg.Event.MoonPhase
	if !cfg.IsEventEnabled(EventMoonPhase) || len(moon.Allowed) != 1 || moon.Allowed[0] != "full_moon" || moon.Timezone != "UTC" {
		t.Errorf("unexpected moon phase config: %+v", moon)
	}
	if cfg.IsEventEnabled(EventRandom) {
		t.Error("expected undeclared random event to be disabled")
	}

	if cfg.Event.Holiday.Country != "US" {
		t.Errorf("expected normalized country US, got %q", cfg.Event.Holiday.Country)
	}
	if cfg.Event.Weather.Allowed[0] != "rain" || cfg.Event.Weather.Allowed[1] != "snow" {
		t.Errorf("expected lowercased weather allowed values, got %v", cfg.Event.Weather.Allowed)
	}
	loc, err := cfg.LocationFor("")
	if err != nil || loc.String() != "Asia/Seoul" {
		t.Fatalf("expected Asia/Seoul location, got %v, %v", loc, err)
	}

	omittedCfg, err := Parse([]byte(`
[event]
priority = []
`))
	if err != nil {
		t.Fatal(err)
	}
	if omittedCfg.HasTargets() {
		t.Error("expected omitted targets to report HasTargets() == false")
	}

	emptyTargetsCfg, err := Parse([]byte(`
targets = []
[event]
priority = []
`))
	if err != nil {
		t.Fatal(err)
	}
	if !emptyTargetsCfg.HasTargets() || len(emptyTargetsCfg.Targets) != 0 {
		t.Errorf("expected explicit empty targets, got defined=%v targets=%v", emptyTargetsCfg.HasTargets(), emptyTargetsCfg.Targets)
	}
}

func TestParseValidationErrors(t *testing.T) {
	cases := []struct {
		name    string
		toml    string
		wantSub string
	}{
		{
			name: "unknown target",
			toml: `
targets = ["unknown"]
[event]
priority = []
`,
			wantSub: `unknown target "unknown"`,
		},
		{
			name: "duplicate target",
			toml: `
targets = ["gravatar", "gravatar"]
[event]
priority = []
`,
			wantSub: `duplicate target "gravatar"`,
		},
		{
			name: "unknown top-level key",
			toml: `
foo = "bar"
[event]
priority = []
`,
			wantSub: "unknown configuration keys: foo",
		},
		{
			name: "unknown event in priority",
			toml: `
[event]
priority = ["mood"]
`,
			wantSub: `unknown event "mood"`,
		},
		{
			name: "duplicate event in priority",
			toml: `
[event]
priority = ["weekday", "weekday"]
[event.weekday]
`,
			wantSub: `duplicate event "weekday"`,
		},
		{
			name: "empty priority with enabled event",
			toml: `
[event.weekday]
`,
			wantSub: "event.priority must list at least one event",
		},
		{
			name: "weather missing coordinates",
			toml: `
[event]
priority = ["weather"]
[event.weather]
allowed = ["rain"]
`,
			wantSub: "event.weather.lat is required",
		},
		{
			name: "weather invalid latitude",
			toml: `
[event]
priority = ["weather"]
[event.weather]
lat = 95.0
lon = 127.0
`,
			wantSub: "event.weather.lat must be between -90 and 90",
		},
		{
			name: "weather invalid condition",
			toml: `
[event]
priority = ["weather"]
[event.weather]
lat = 0.0
lon = 0.0
allowed = ["tornado"]
`,
			wantSub: `unsupported value "tornado"`,
		},
		{
			name: "holiday invalid country",
			toml: `
[event]
priority = ["holiday"]
[event.holiday]
country = "USA"
`,
			wantSub: "2-letter ISO country code",
		},
		{
			name: "weekday invalid day",
			toml: `
[event]
priority = ["weekday"]
[event.weekday]
allowed = ["monday"]
`,
			wantSub: `unsupported value "monday"`,
		},
		{
			name: "month invalid key",
			toml: `
[event]
priority = ["month"]
[event.month]
allowed = ["january"]
`,
			wantSub: `event.month.allowed contains unsupported value "january"`,
		},
		{
			name: "month invalid timezone",
			toml: `
[event]
priority = ["month"]
[event.month]
timezone = "Mars/Olympus"
`,
			wantSub: "event.month.timezone",
		},
		{
			name: "leap day invalid key",
			toml: `
[event]
priority = ["leap_day"]
[event.leap_day]
allowed = ["02-29"]
`,
			wantSub: `event.leap_day.allowed contains unsupported value "02-29"`,
		},
		{
			name: "leap day invalid timezone",
			toml: `
[event]
priority = ["leap_day"]
[event.leap_day]
timezone = "Mars/Olympus"
`,
			wantSub: "event.leap_day.timezone",
		},
		{
			name: "date missing allowed",
			toml: `
[event]
priority = ["date"]
[event.date]
`,
			wantSub: "event.date.allowed must contain at least one date",
		},
		{
			name: "date invalid format",
			toml: `
[event]
priority = ["date"]
[event.date]
allowed = ["2026-02-30"]
`,
			wantSub: `invalid date "2026-02-30"`,
		},
		{
			name: "season invalid mode",
			toml: `
[event]
priority = ["season"]
[event.season]
mode = "monthly"
`,
			wantSub: `event.season.mode must be "always" or "change"`,
		},
		{
			name:    "moon phase missing priority",
			toml:    "[event.moon_phase]",
			wantSub: "event.priority must list at least one event",
		},
		{
			name: "unsupported moon phase",
			toml: `
[event]
priority = ["moon_phase"]
[event.moon_phase]
allowed = ["eclipse"]
`,
			wantSub: `event.moon_phase.allowed contains unsupported value "eclipse"`,
		},
		{
			name: "invalid moon phase timezone",
			toml: `
[event]
priority = ["moon_phase"]
[event.moon_phase]
timezone = "Mars/Olympus"
`,
			wantSub: `event.moon_phase.timezone "Mars/Olympus" is invalid`,
		},
		{
			name: "invalid timezone",
			toml: `
timezone = "Mars/Olympus"
[event]
priority = []
`,
			wantSub: `timezone "Mars/Olympus" is invalid`,
		},
		{
			name: "random path traversal key",
			toml: `
[event]
priority = ["random"]
[event.random]
allowed = ["../secret"]
`,
			wantSub: `invalid key "../secret"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.toml))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantSub)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("expected error containing %q, got:\n%v", tc.wantSub, err)
			}
		})
	}
}
