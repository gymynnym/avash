# Set Command

[🇺🇸 English](set.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](set.ko-KR.md)

`avash set <image-path>` updates all selected target [providers](../providers/_index.md) directly to the given image file without evaluating events.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-c`, `--config-file` | `avash.toml` (optional when omitted) | Path to a [TOML configuration file](../config/toml.md) to read `targets`. Required only when passed explicitly. |
| `-t`, `--target` | `targets` in `avash.toml` | Comma-separated list of target providers (overrides `targets` in `avash.toml`; pass `-t ""` to skip all targets). |
| `--dry-run` | `false` | Validates the image and resolved targets without modifying any provider. |

## Usage Examples

```sh
# Auto-detect configured providers from environment variables
GRAVATAR_ACCESS_TOKEN=... \
GRAVATAR_EMAIL=you@example.com \
avash set new-avatar.png

# Explicitly select targets on the command line (flags may appear before or after the path)
avash set new-avatar.png -t gravatar,bluesky,slack,discord

# Use targets defined in avash.toml
avash set -c avash.toml new-avatar.png
```

## Behavior

1. Resolves target providers in order: `-t` / `--target` flag, `targets` in `avash.toml` (when present), or automatic detection of providers whose credential environment variables are configured.
2. When the resolved target list is empty (`targets = []` or `-t ""`), exits cleanly without calling any external API.
3. Validates required environment variables for every resolved provider and loads `<image-path>` with a SHA-256 deduplication tag (`avash:set/<name>:<sha256-prefix>`).
4. Synchronizes the image across all selected target providers concurrently and prints per-provider results.
