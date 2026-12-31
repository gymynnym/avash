# Avatar Directory Layout

[🇺🇸 English](avatars.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](avatars.ko-KR.md)

Avatar images are resolved from `<avatar-dir>/<event>/<key>.<ext>` where `<avatar-dir>` defaults to `./avatars` and can be changed with `-d` / `--avatar-dir`.

## Examples

- `./avatars/weather/rain.png`
- `./avatars/weather/snow.png`
- `./avatars/holiday/christmas.png`
- `./avatars/holiday/thanksgiving.png`
- `./avatars/weekday/mon.png`
- `./avatars/month/jan.png`
- `./avatars/leap_day/leap_day.png`
- `./avatars/leap_day/leap_year.png`
- `./avatars/date/2026-12-25.png`
- `./avatars/date/12-25.png`
- `./avatars/season/winter.png`
- `./avatars/moon_phase/full_moon.png`
- `./avatars/random/avatar-1.png`

## Supported Extensions and Hashing

`avash` searches extensions in order: `.png`, `.jpg`, `.jpeg`, `.webp`, `.avif`, `.gif`. When an image is loaded, `avash` computes its SHA-256 digest and formats a tag `avash:<event>/<key>:<first-12-hex-chars>`. [Gravatar](../providers/gravatar.md) uses this tag to detect duplicates. Other [providers](../providers/_index.md) follow their own upload rules.

To generate these files automatically from a single base avatar and transparent overlays, use [`avash generate`](../cli/generate.md).
