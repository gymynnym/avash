# avash Architecture

[🇺🇸 English](ARCHITECTURE.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](ARCHITECTURE.ko-KR.md)

`avash` is a Go CLI program and composite GitHub Action that evaluates event rules and synchronizes the active avatar across configured providers.

## Directory Structure

- `cmd/avash/`: CLI executable entrypoint
- `internal/`: Private application packages
  - `api/bluesky/`: Bluesky AT Protocol XRPC HTTP client
  - `api/discord/`: Discord bot avatar HTTP client
  - `api/gravatar/`: Gravatar REST API v3 and WordPress.com OAuth2 HTTP client
  - `api/holiday/`: Nager.Date public holiday API client
  - `api/openmeteo/`: Open-Meteo current weather API client
  - `api/slack/`: Slack Web API (`users.setPhoto`) HTTP client
  - `avatar/`: Avatar image file resolution and SHA-256 fingerprint tagging
  - `cli/`: Subcommand parsing (`run`, `set`, `generate`, `auth`), target resolution, and execution flow
  - `config/`: Single TOML loader, normalization, and schema validation
  - `event/`: Concurrent event fetcher, priority engine, and event implementations
  - `generate/`: Transparent overlay resolution, Catmull-Rom scaling, and alpha compositing
  - `gravatar/`: Gravatar avatar deduplication and synchronization service
  - `provider/`: Target provider interface, registry, auto-detection, and concurrent fan-out sync
- `examples/`: Sample `avash.toml` configuration and transparent overlay assets (`overlays/`)
- `scripts/hooks/`: Repository validation scripts executed by `mise` and Lefthook
- `docs/`: Project documentation
  - `features/`: Detailed feature documentation
  - `development/`: Development environment, verification checks, CI, and release guides
  - `screenshots/`: Setup screenshots referenced from documentation
- `action.yml`: Composite GitHub Action definition

Each documentation folder's `_index.md` serves strictly as an entry index, containing only a title, language links, a one-line summary, and a bullet list linking the folder's detail documents.

## Features

| Feature | Description |
| --- | --- |
| [CLI](features/cli/_index.md) | Runs event-driven updates (`run`), direct image updates (`set`), transparent overlay compositing (`generate`), and one-time OAuth2 token issuance (`auth`). |
| [Configuration](features/config/_index.md) | Defines the `avash.toml` schema and avatar image directory conventions. |
| [Events](features/events/_index.md) | Evaluates weather, holiday, weekday, month, leap day, date, season, moon phase, and random events in priority order. |
| [Providers](features/providers/_index.md) | Synchronizes avatars to supported target providers (`gravatar`, `bluesky`, `slack`, `discord`). |
| [GitHub Action](features/action/_index.md) | Automates scheduled avatar shifts in GitHub Actions workflows. |

## Development

See the [development documentation](development/_index.md) for environment setup, linting, formatting, testing, vulnerability auditing, CI, releases, and Git hooks.
