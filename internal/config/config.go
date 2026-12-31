package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

const (
	EventWeather   = "weather"
	EventHoliday   = "holiday"
	EventWeekday   = "weekday"
	EventMonth     = "month"
	EventLeapDay   = "leap_day"
	EventDate      = "date"
	EventSeason    = "season"
	EventMoonPhase = "moon_phase"
	EventRandom    = "random"

	LeapDayKey  = "leap_day"
	LeapYearKey = "leap_year"

	SeasonModeAlways = "always"
	SeasonModeChange = "change"

	TargetGravatar = "gravatar"
	TargetBluesky  = "bluesky"
	TargetSlack    = "slack"
	TargetDiscord  = "discord"
)

var (
	ValidTargets     = []string{TargetGravatar, TargetBluesky, TargetSlack, TargetDiscord}
	ValidEvents      = []string{EventWeather, EventHoliday, EventWeekday, EventMonth, EventLeapDay, EventDate, EventSeason, EventMoonPhase, EventRandom}
	ValidWeathers    = []string{"clear", "cloudy", "rain", "snow"}
	ValidWeekdays    = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	ValidMonths      = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
	ValidLeapDayKeys = []string{LeapDayKey, LeapYearKey}
	ValidSeasons     = []string{"spring", "summer", "autumn", "winter"}
	ValidMoonPhases  = []string{
		"new_moon", "waxing_crescent", "first_quarter", "waxing_gibbous",
		"full_moon", "waning_gibbous", "last_quarter", "waning_crescent",
	}
)

type Config struct {
	Timezone       string         `toml:"timezone"`
	DefaultAvatar  string         `toml:"default_avatar"`
	Targets        []string       `toml:"targets"`
	Generate       GenerateConfig `toml:"generate"`
	Event          EventConfig    `toml:"event"`
	targetsDefined bool
}

type GenerateConfig struct {
	Base       string `toml:"base"`
	OverlayDir string `toml:"overlay_dir"`
}

type EventConfig struct {
	Priority  []string       `toml:"priority"`
	Weather   WeatherConfig  `toml:"weather"`
	Holiday   HolidayConfig  `toml:"holiday"`
	Weekday   CalendarConfig `toml:"weekday"`
	Month     CalendarConfig `toml:"month"`
	LeapDay   CalendarConfig `toml:"leap_day"`
	Date      DateConfig     `toml:"date"`
	Season    SeasonConfig   `toml:"season"`
	MoonPhase CalendarConfig `toml:"moon_phase"`
	Random    RandomConfig   `toml:"random"`
}

type WeatherConfig struct {
	Enabled *bool    `toml:"enabled"`
	Allowed []string `toml:"allowed"`
	Lat     *float64 `toml:"lat"`
	Lon     *float64 `toml:"lon"`
	defined bool
}

type HolidayConfig struct {
	Enabled  *bool    `toml:"enabled"`
	Country  string   `toml:"country"`
	Allowed  []string `toml:"allowed"`
	Timezone string   `toml:"timezone"`
	defined  bool
}

type CalendarConfig struct {
	Enabled  *bool    `toml:"enabled"`
	Allowed  []string `toml:"allowed"`
	Timezone string   `toml:"timezone"`
	defined  bool
}

type DateConfig struct {
	Enabled  *bool    `toml:"enabled"`
	Allowed  []string `toml:"allowed"`
	Timezone string   `toml:"timezone"`
	defined  bool
}

type SeasonConfig struct {
	Enabled  *bool    `toml:"enabled"`
	Mode     string   `toml:"mode"`
	Allowed  []string `toml:"allowed"`
	Timezone string   `toml:"timezone"`
	defined  bool
}

type RandomConfig struct {
	Enabled *bool    `toml:"enabled"`
	Allowed []string `toml:"allowed"`
	defined bool
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %q: %w", path, err)
	}
	cfg, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("invalid config file %q: %w", path, err)
	}
	return cfg, nil
}

func Parse(data []byte) (*Config, error) {
	var cfg Config
	meta, err := toml.Decode(string(data), &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to decode TOML: %w", err)
	}

	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, len(undecoded))
		for i, key := range undecoded {
			keys[i] = key.String()
		}
		return nil, fmt.Errorf("unknown configuration keys: %s", strings.Join(keys, ", "))
	}

	cfg.targetsDefined = meta.IsDefined("targets")
	cfg.Event.Weather.defined = meta.IsDefined("event", EventWeather)
	cfg.Event.Holiday.defined = meta.IsDefined("event", EventHoliday)
	cfg.Event.Weekday.defined = meta.IsDefined("event", EventWeekday)
	cfg.Event.Month.defined = meta.IsDefined("event", EventMonth)
	cfg.Event.LeapDay.defined = meta.IsDefined("event", EventLeapDay)
	cfg.Event.Date.defined = meta.IsDefined("event", EventDate)
	cfg.Event.Season.defined = meta.IsDefined("event", EventSeason)
	cfg.Event.MoonPhase.defined = meta.IsDefined("event", EventMoonPhase)
	cfg.Event.Random.defined = meta.IsDefined("event", EventRandom)

	cfg.normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) normalize() {
	c.Timezone = strings.TrimSpace(c.Timezone)
	c.DefaultAvatar = strings.TrimSpace(c.DefaultAvatar)
	c.Targets = normalizeLowerSlice(c.Targets)
	c.Generate.Base = strings.TrimSpace(c.Generate.Base)
	c.Generate.OverlayDir = strings.TrimSpace(c.Generate.OverlayDir)
	for i, name := range c.Event.Priority {
		c.Event.Priority[i] = strings.ToLower(strings.TrimSpace(name))
	}
	c.Event.Weather.Allowed = normalizeLowerSlice(c.Event.Weather.Allowed)
	c.Event.Holiday.Country = strings.ToUpper(strings.TrimSpace(c.Event.Holiday.Country))
	c.Event.Holiday.Allowed = normalizeLowerSlice(c.Event.Holiday.Allowed)
	c.Event.Holiday.Timezone = strings.TrimSpace(c.Event.Holiday.Timezone)
	c.Event.Weekday.normalize()
	c.Event.Month.normalize()
	c.Event.LeapDay.normalize()
	c.Event.Date.Allowed = normalizeTrimSlice(c.Event.Date.Allowed)
	c.Event.Date.Timezone = strings.TrimSpace(c.Event.Date.Timezone)
	c.Event.Season.Mode = strings.ToLower(strings.TrimSpace(c.Event.Season.Mode))
	if c.Event.Season.Mode == "" {
		c.Event.Season.Mode = SeasonModeAlways
	}
	c.Event.Season.Allowed = normalizeLowerSlice(c.Event.Season.Allowed)
	c.Event.Season.Timezone = strings.TrimSpace(c.Event.Season.Timezone)
	c.Event.MoonPhase.normalize()
	c.Event.Random.Allowed = normalizeTrimSlice(c.Event.Random.Allowed)
}

func (c *Config) Validate() error {
	var errs []error

	if c.Timezone != "" {
		if _, err := time.LoadLocation(c.Timezone); err != nil {
			errs = append(errs, fmt.Errorf("timezone %q is invalid: %w", c.Timezone, err))
		}
	}

	seenTargets := make(map[string]bool, len(c.Targets))
	for _, name := range c.Targets {
		if !slices.Contains(ValidTargets, name) {
			errs = append(errs, fmt.Errorf("targets contains unknown target %q (valid: %s)", name, strings.Join(ValidTargets, ", ")))
			continue
		}
		if seenTargets[name] {
			errs = append(errs, fmt.Errorf("targets contains duplicate target %q", name))
		}
		seenTargets[name] = true
	}

	seenPriority := make(map[string]bool, len(c.Event.Priority))
	for _, name := range c.Event.Priority {
		if !slices.Contains(ValidEvents, name) {
			errs = append(errs, fmt.Errorf("event.priority contains unknown event %q", name))
			continue
		}
		if seenPriority[name] {
			errs = append(errs, fmt.Errorf("event.priority contains duplicate event %q", name))
		}
		seenPriority[name] = true
	}

	if len(c.Event.Priority) == 0 && slices.ContainsFunc(ValidEvents, c.IsEventEnabled) {
		errs = append(errs, errors.New("event.priority must list at least one event when events are enabled"))
	}

	if c.Event.Weather.IsEnabled() {
		if c.Event.Weather.Lat == nil {
			errs = append(errs, errors.New("event.weather.lat is required when event.weather is enabled"))
		} else if *c.Event.Weather.Lat < -90 || *c.Event.Weather.Lat > 90 {
			errs = append(errs, fmt.Errorf("event.weather.lat must be between -90 and 90, got %v", *c.Event.Weather.Lat))
		}
		if c.Event.Weather.Lon == nil {
			errs = append(errs, errors.New("event.weather.lon is required when event.weather is enabled"))
		} else if *c.Event.Weather.Lon < -180 || *c.Event.Weather.Lon > 180 {
			errs = append(errs, fmt.Errorf("event.weather.lon must be between -180 and 180, got %v", *c.Event.Weather.Lon))
		}
		for _, v := range c.Event.Weather.Allowed {
			if !slices.Contains(ValidWeathers, v) {
				errs = append(errs, fmt.Errorf("event.weather.allowed contains unsupported value %q (valid: %s)", v, strings.Join(ValidWeathers, ", ")))
			}
		}
	}

	if c.Event.Holiday.IsEnabled() {
		if !isISOAlpha2(c.Event.Holiday.Country) {
			errs = append(errs, fmt.Errorf("event.holiday.country must be a 2-letter ISO country code (e.g. US, KR), got %q", c.Event.Holiday.Country))
		}
		if err := validateOptionalTimezone("event.holiday.timezone", c.Event.Holiday.Timezone); err != nil {
			errs = append(errs, err)
		}
	}

	errs = append(errs, c.Event.Weekday.validate(EventWeekday, ValidWeekdays)...)
	errs = append(errs, c.Event.Month.validate(EventMonth, ValidMonths)...)
	errs = append(errs, c.Event.LeapDay.validate(EventLeapDay, ValidLeapDayKeys)...)

	if c.Event.Date.IsEnabled() {
		if len(c.Event.Date.Allowed) == 0 {
			errs = append(errs, errors.New("event.date.allowed must contain at least one date (YYYY-MM-DD or MM-DD) when event.date is enabled"))
		}
		for _, v := range c.Event.Date.Allowed {
			if !isValidDatePattern(v) {
				errs = append(errs, fmt.Errorf("event.date.allowed contains invalid date %q (expected YYYY-MM-DD or MM-DD)", v))
			}
		}
		if err := validateOptionalTimezone("event.date.timezone", c.Event.Date.Timezone); err != nil {
			errs = append(errs, err)
		}
	}

	if c.Event.Season.IsEnabled() {
		if c.Event.Season.Mode != SeasonModeAlways && c.Event.Season.Mode != SeasonModeChange {
			errs = append(errs, fmt.Errorf("event.season.mode must be %q or %q, got %q", SeasonModeAlways, SeasonModeChange, c.Event.Season.Mode))
		}
		for _, v := range c.Event.Season.Allowed {
			if !slices.Contains(ValidSeasons, v) {
				errs = append(errs, fmt.Errorf("event.season.allowed contains unsupported value %q (valid: %s)", v, strings.Join(ValidSeasons, ", ")))
			}
		}
		if err := validateOptionalTimezone("event.season.timezone", c.Event.Season.Timezone); err != nil {
			errs = append(errs, err)
		}
	}

	errs = append(errs, c.Event.MoonPhase.validate(EventMoonPhase, ValidMoonPhases)...)

	if c.Event.Random.IsEnabled() {
		for _, v := range c.Event.Random.Allowed {
			if v == "" || strings.ContainsAny(v, `/\`) || strings.Contains(v, "..") {
				errs = append(errs, fmt.Errorf("event.random.allowed contains invalid key %q", v))
			}
		}
	}

	return errors.Join(errs...)
}

func (c *Config) HasTargets() bool {
	return c.targetsDefined
}

func (c *Config) IsEventEnabled(name string) bool {
	switch name {
	case EventWeather:
		return c.Event.Weather.IsEnabled()
	case EventHoliday:
		return c.Event.Holiday.IsEnabled()
	case EventWeekday:
		return c.Event.Weekday.IsEnabled()
	case EventMonth:
		return c.Event.Month.IsEnabled()
	case EventLeapDay:
		return c.Event.LeapDay.IsEnabled()
	case EventDate:
		return c.Event.Date.IsEnabled()
	case EventSeason:
		return c.Event.Season.IsEnabled()
	case EventMoonPhase:
		return c.Event.MoonPhase.IsEnabled()
	case EventRandom:
		return c.Event.Random.IsEnabled()
	default:
		return false
	}
}

func (c *Config) LocationFor(eventTimezone string) (*time.Location, error) {
	tz := strings.TrimSpace(eventTimezone)
	if tz == "" {
		tz = c.Timezone
	}
	if tz == "" {
		return time.UTC, nil
	}
	return time.LoadLocation(tz)
}

func (c *CalendarConfig) normalize() {
	c.Allowed = normalizeLowerSlice(c.Allowed)
	c.Timezone = strings.TrimSpace(c.Timezone)
}

func (c CalendarConfig) validate(name string, keys []string) []error {
	if !c.IsEnabled() {
		return nil
	}
	var errs []error
	for _, key := range c.Allowed {
		if !slices.Contains(keys, key) {
			errs = append(errs, fmt.Errorf("event.%s.allowed contains unsupported value %q (valid: %s)", name, key, strings.Join(keys, ", ")))
		}
	}
	if err := validateOptionalTimezone("event."+name+".timezone", c.Timezone); err != nil {
		errs = append(errs, err)
	}
	return errs
}

func (w WeatherConfig) IsEnabled() bool  { return isTableEnabled(w.defined, w.Enabled) }
func (h HolidayConfig) IsEnabled() bool  { return isTableEnabled(h.defined, h.Enabled) }
func (c CalendarConfig) IsEnabled() bool { return isTableEnabled(c.defined, c.Enabled) }
func (d DateConfig) IsEnabled() bool     { return isTableEnabled(d.defined, d.Enabled) }
func (s SeasonConfig) IsEnabled() bool   { return isTableEnabled(s.defined, s.Enabled) }
func (r RandomConfig) IsEnabled() bool   { return isTableEnabled(r.defined, r.Enabled) }

func isTableEnabled(defined bool, explicit *bool) bool {
	if !defined {
		return false
	}
	if explicit != nil {
		return *explicit
	}
	return true
}

func validateOptionalTimezone(field, tz string) error {
	if tz == "" {
		return nil
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return fmt.Errorf("%s %q is invalid: %w", field, tz, err)
	}
	return nil
}

func isISOAlpha2(code string) bool {
	if len(code) != 2 {
		return false
	}
	for i := range code {
		if code[i] < 'A' || code[i] > 'Z' {
			return false
		}
	}
	return true
}

func isValidDatePattern(value string) bool {
	if len(value) == len("2006-01-02") {
		_, err := time.Parse("2006-01-02", value)
		return err == nil
	}
	if len(value) == len("01-02") {
		_, err := time.Parse("2006-01-02", "2000-"+value)
		return err == nil
	}
	return false
}

func normalizeLowerSlice(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strings.ToLower(strings.TrimSpace(v))
	}
	return out
}

func normalizeTrimSlice(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strings.TrimSpace(v)
	}
	return out
}
