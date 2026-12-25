# Weather Event

[🇺🇸 English](weather.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](weather.ko-KR.md)

`weather` queries the Open-Meteo Forecast API (`current=weather_code`) for the configured coordinates and maps WMO weather codes to avatar keys.

## Configuration

```toml
[event.weather]
lat = 37.5665
lon = 126.9780
allowed = ["rain", "snow"]
```

- `lat`, `lon`: required latitude (`-90` to `90`) and longitude (`-180` to `180`).
- `allowed`: optional subset of `clear`, `cloudy`, `rain`, `snow`. When omitted, all four weather keys are allowed.

## WMO Code Mapping

| Avatar Key | WMO Weather Codes |
| --- | --- |
| `clear` | `0`, `1` |
| `cloudy` | `2`, `3`, `45`, `48` |
| `rain` | `51`, `53`, `55`, `56`, `57`, `61`, `63`, `65`, `66`, `67`, `80`, `81`, `82`, `95`, `96`, `97`, `99` |
| `snow` | `71`, `73`, `75`, `77`, `85`, `86` |
