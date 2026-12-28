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

## Month

```toml
[event.month]
allowed = ["jan", "dec"]
timezone = "Asia/Seoul"
```

The keys from January through December are `jan`, `feb`, `mar`, `apr`, `may`, `jun`, `jul`, `aug`, `sep`, `oct`, `nov`, `dec`. Omit `allowed` to accept every month.

## Leap Day

```toml
[event.leap_day]
allowed = ["leap_day"]
timezone = "Asia/Seoul"
```

- `leap_day` matches only February 29. `leap_year` matches every day in a leap year.
- Omitting `allowed` enables both keys. On February 29, `leap_day` takes precedence regardless of list order. If that key is excluded or its image is missing, the event checks for a `leap_year` image when allowed.
- In a common year, evaluation continues with the next event.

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

## Moon Phase

```toml
[event.moon_phase]
allowed = ["new_moon", "full_moon"]
timezone = "Asia/Seoul"
```

For each local date, `moon_phase` estimates the difference between the ecliptic longitudes of the [Moon](https://ntrs.nasa.gov/api/citations/19890004071/downloads/19890004071.pdf#page=90) and the [Sun](https://aa.usno.navy.mil/faq/sun_approx) at local noon. It selects the nearest phase in 45-degree steps. The key stays the same throughout the day, and a phase such as `full_moon` can match several days in a row.

Omit `allowed` to accept every phase. The keys in cycle order are `new_moon`, `waxing_crescent`, `first_quarter`, `waxing_gibbous`, `full_moon`, `waning_gibbous`, `last_quarter`, and `waning_crescent`.
