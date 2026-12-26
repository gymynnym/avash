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
| `-t`, `--target` | `targets` in `avash.toml` | Comma-separated list of target providers (overrides `targets` in `avash.toml`; pass `-t ""` to skip all targets). |
| `--dry-run` | `false` | Evaluates events and prints the matched avatar and targets without calling provider mutation APIs. |

## Execution Flow

1. Loads and validates the TOML configuration file and resolves target providers from `-t` / `--target`, `targets` in `avash.toml`, or configured provider credentials (when `targets = []`, exits immediately without updating).
2. Validates required environment variables for every resolved target provider (for `gravatar`, `GRAVATAR_ACCESS_TOKEN` and `GRAVATAR_EMAIL`).
3. Fetches external API data concurrently in goroutines for enabled events in `event.priority` (such as [`weather`](../events/weather.md) and [`holiday`](../events/holiday.md)).
4. Evaluates enabled events in `event.priority` order until one matches and resolves to a local avatar file. If no event matches and `default_avatar` is set in [avash.toml](../config/toml.md), falls back to that default image (otherwise exits without changing any provider).
5. Synchronizes the selected image to all resolved target providers concurrently. For `gravatar`, calls `GET /v3/me/avatars?selected_email_hash=<EMAIL_HASH>` to prevent duplicate updates:
   - If an avatar tagged with `avash:<event>/<key>:<sha256-prefix>` is already `selected`, skips modification and logs `unchanged`.
   - If the tagged avatar exists on Gravatar but is inactive, activates it with `POST /v3/me/avatars/{imageId}/email`.
   - Otherwise uploads the image with `POST /v3/me/avatars?selected_email_hash=<EMAIL_HASH>&select_avatar=true` and records the tag via `PATCH /v3/me/avatars/{imageId}`.
6. Logs whether the avatar changed and exits.
