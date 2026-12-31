# TOML Configuration

[🇺🇸 English](toml.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](toml.ko-KR.md)

`avash` reads all event rules from a single TOML file (default: `avash.toml`, sample in [examples/avash.toml](../../../examples/avash.toml)).

## Activation Rules

- Declaring an `[event.<name>]` table sets `enabled` to `true` by default.
- Omitting an `[event.<name>]` table leaves that event disabled (`false`).
- Setting `enabled = false` explicitly disables a declared event table without deleting its settings.
- Unknown TOML keys fail validation so typos are caught before API calls run.

## Top-Level and Event Schema

```toml
timezone = "Asia/Seoul"
default_avatar = "default.png"
targets = ["gravatar", "bluesky", "slack", "discord"]

[generate]
base = "default.png"
overlay_dir = "./overlays"

[event]
priority = ["weather", "holiday", "date", "leap_day", "weekday", "month", "season", "moon_phase", "random"]

[event.weather]
lat = 37.5665
lon = 126.9780
allowed = ["rain", "snow"]

[event.holiday]
country = "US"
allowed = ["christmas", "thanksgiving"]
enabled = false
```

- `timezone`: optional IANA timezone identifier (defaults to `UTC`). Individual calendar events (`holiday`, `weekday`, `month`, `leap_day`, `date`, `season`, `moon_phase`) can override it with their own `timezone` field.
- `default_avatar`: optional fallback avatar image applied by [`avash run`](../cli/run.md) when no event matches (resolved directly or relative to `--avatar-dir`). Also used as a fallback base image by [`avash generate`](../cli/generate.md) when `-b` and `generate.base` are omitted.
- `targets`: optional list of target [providers](../providers/_index.md) to update (`gravatar`, `bluesky`, `slack`, `discord`). When omitted, `avash` automatically selects every registered provider whose credential environment variables are configured. Setting `targets = []` skips all provider updates. Can be overridden per invocation with `-t` / `--target`.
- `generate.base` / `generate.overlay_dir`: optional default paths for [`avash generate`](../cli/generate.md); CLI flags `-b` and `-o` override these values when provided.
- `event.priority`: ordered list of event names evaluated by the [priority engine](../events/priority.md). Duplicate or unknown names fail validation.
