# Generate Command

[🇺🇸 English](generate.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](generate.ko-KR.md)

`avash generate` composites transparent overlay image files from `--overlay-dir` on top of a base avatar image to produce PNG files for active events configured in [avash.toml](../config/toml.md).

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-b`, `--base` | `generate.base` or `default_avatar` in `avash.toml` | Path to the base avatar image (PNG, JPEG, WebP, AVIF, or GIF). Required via flag or config. |
| `-c`, `--config-file` | `avash.toml` | Path to the [TOML configuration file](../config/toml.md). |
| `-a`, `--avatar-dir` | `./avatars` | Output directory where `<event>/<key>.png` files are written (`-d` is also accepted as an alias). |
| `-o`, `--overlay-dir` | `generate.overlay_dir` or `./overlays` | Directory of transparent overlay images (`<overlay-dir>/<event>/<key>.<ext>`). |
| `-f`, `--force` | `false` | Overwrite existing avatar files instead of skipping them. |
| `--dry-run` | `false` | Print planned generation targets and matched overlay paths without writing files. |

## Target Selection

Only enabled events listed in `event.priority` are evaluated:

- `weather`: `allowed` keys, or `clear`, `cloudy`, `rain`, `snow` when omitted.
- `holiday`: `allowed` keys, or keys found under `<overlay-dir>/holiday/`.
- `weekday`: `allowed` keys, or `sun` through `sat` when omitted.
- `month`: `allowed` keys, or `jan` through `dec` when omitted.
- `leap_day`: `allowed` keys, or both `leap_day` and `leap_year` when omitted.
- `date`: keys configured in `allowed` (`YYYY-MM-DD`, `MM-DD`).
- `season`: `allowed` keys, or `spring`, `summer`, `autumn`, `winter` when omitted.
- `moon_phase`: `allowed` keys, or all [moon phase keys](../events/calendar.md#moon-phase) when omitted.
- `random`: `allowed` keys, or keys found under `<overlay-dir>/random/`.

## Overlay Resolution and Compositing

1. Searches `<overlay-dir>/<event>/<key>.<ext>` (`.png`, `.jpg`, `.jpeg`, `.webp`, `.avif`, `.gif`). See [examples/overlays](../../../examples/overlays) for sample manga-style transparent overlays (`weather`, `holiday`, `season`).
2. Only targets with a matching overlay file under `--overlay-dir` are generated; targets without an overlay file are reported as `skipped (no overlay)` and no file is written.
3. Overlays with dimensions different from the base avatar are resized using Catmull-Rom resampling and composited over the base image with Porter-Duff Source-Over alpha blending, then encoded as PNG into [`<avatar-dir>`](../config/avatars.md).
