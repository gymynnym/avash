# Calendar Events

[🇺🇸 English](calendar.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](calendar.ko-KR.md)

Calendar events evaluate local dates without external HTTP requests, using the event `timezone`, top-level `timezone`, or `UTC`.

## Weekday

```toml
[event.weekday]
allowed = ["mon", "fri"]
timezone = "Asia/Seoul"
```

- Keys: `sun`, `mon`, `tue`, `wed`, `thu`, `fri`, `sat`.
- When `allowed` is omitted, every weekday is eligible.

## Date

```toml
[event.date]
allowed = ["2026-12-25", "12-25"]
timezone = "Asia/Seoul"
```

- `allowed` is required and accepts exact dates (`YYYY-MM-DD`) and recurring annual dates (`MM-DD`).
- Exact `YYYY-MM-DD` matches take precedence over `MM-DD` when both match today.

## Season

```toml
[event.season]
mode = "always"
allowed = ["spring", "summer", "autumn", "winter"]
timezone = "Asia/Seoul"
```

- Seasons follow meteorological months: `spring` (March to May), `summer` (June to August), `autumn` (September to November), and `winter` (December to February).
- `mode = "always"` (default) matches every day of the current season.
- `mode = "change"` matches only on season change dates (March 1, June 1, September 1, December 1).
