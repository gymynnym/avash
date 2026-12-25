# Run Command

[🇺🇸 English](run.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](run.ko-KR.md)

`avash run` validates credentials and configuration, fetches external event inputs concurrently, selects the highest-priority matching event, and updates Gravatar only when needed.

## Required Environment Variables

| Variable | Description |
| --- | --- |
| `GRAVATAR_ACCESS_TOKEN` | Gravatar OAuth2 Bearer token issued by [`avash auth`](auth.md). |
| `GRAVATAR_EMAIL` | Gravatar account email address (automatically trimmed, lowercased, and hashed with SHA-256). |

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-c`, `--config-file` | `avash.toml` | Path to the [TOML configuration file](../config/toml.md). |
| `-d`, `--avatar-dir` | `./avatars` | Path to the [avatar image directory](../config/avatars.md). |
| `--dry-run` | `false` | Evaluates events and prints the matched avatar without calling Gravatar mutation APIs. |

## Execution Flow

1. Validates `GRAVATAR_ACCESS_TOKEN` and `GRAVATAR_EMAIL`, computes the SHA-256 email hash internally, and exits with an actionable error message if either is missing or malformed.
2. Loads and validates the TOML configuration file.
3. Fetches external API data concurrently in goroutines for enabled events in `event.priority` (such as [`weather`](../events/weather.md) and [`holiday`](../events/holiday.md)).
4. Evaluates enabled events in `event.priority` order until one matches and resolves to a local avatar file. If no event matches and `default_avatar` is set in [avash.toml](../config/toml.md), falls back to that default image (otherwise exits without changing Gravatar).
5. Calls `GET /v3/me/avatars?selected_email_hash=<EMAIL_HASH>` to prevent duplicate updates:
   - If an avatar tagged with `avash:<event>/<key>:<sha256-prefix>` is already `selected`, skips modification and logs `unchanged`.
   - If the tagged avatar exists on Gravatar but is inactive, activates it with `POST /v3/me/avatars/{imageId}/email`.
   - Otherwise uploads the image with `POST /v3/me/avatars?selected_email_hash=<EMAIL_HASH>&select_avatar=true` and records the tag via `PATCH /v3/me/avatars/{imageId}`.
6. Logs whether the avatar changed and exits.
