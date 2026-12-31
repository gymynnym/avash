# Run Command

[🇺🇸 English](run.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](run.ko-KR.md)

`avash run` validates credentials and configuration, fetches external event inputs concurrently, selects the highest-priority matching event, and updates the selected [providers](../providers/_index.md).

## Required Environment Variables

Required environment variables depend on the selected target providers. See [Providers](../providers/_index.md) for per-provider credentials ([Gravatar](../providers/gravatar.md), [Bluesky](../providers/bluesky.md), [Slack](../providers/slack.md), [Discord Bot](../providers/discord.md)).

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-c`, `--config-file` | `avash.toml` | Path to the [TOML configuration file](../config/toml.md). |
| `-d`, `--avatar-dir` | `./avatars` | Path to the [avatar image directory](../config/avatars.md). |
| `-t`, `--target` | `targets` in `avash.toml` | Comma-separated list of target providers (overrides `targets` in `avash.toml`; pass `-t ""` to skip all targets). |
| `--dry-run` | `false` | Evaluates events and prints the matched avatar and targets without calling provider mutation APIs. |

## Execution Flow

1. Loads and validates the TOML configuration file and resolves target providers from `-t` / `--target`, `targets` in `avash.toml`, or configured provider credentials (when `targets = []`, exits immediately without updating).
2. Validates required environment variables for every resolved target provider.
3. Fetches external API data concurrently in goroutines for enabled events in `event.priority` (such as [`weather`](../events/weather.md) and [`holiday`](../events/holiday.md)).
4. Evaluates enabled events in `event.priority` order until one matches and resolves to a local avatar file. If no event matches and `default_avatar` is set in [avash.toml](../config/toml.md), falls back to that default image (otherwise exits without changing any provider).
5. Synchronizes the selected image to all resolved target providers concurrently using each [provider's deduplication rules](../providers/_index.md).
6. Logs per-provider synchronization results and exits.
