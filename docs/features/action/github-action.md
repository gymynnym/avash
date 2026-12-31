# GitHub Action Usage

[🇺🇸 English](github-action.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](github-action.ko-KR.md)

The repository root [action.yml](../../../action.yml) defines a composite GitHub Action that builds and runs [`avash run`](../cli/run.md) against your repository's configuration and avatar directory.

## Inputs

Provide credentials for the [providers](../providers/_index.md) you want to update.

| Input | Required | Default | Description |
| --- | --- | --- | --- |
| `gravatar-access-token` | No | | Gravatar OAuth2 access token stored in GitHub Secrets (`GRAVATAR_ACCESS_TOKEN`). |
| `gravatar-email` | No | | Gravatar account email address (`GRAVATAR_EMAIL`). |
| `bluesky-identifier` | No | | Bluesky handle or DID (`BLUESKY_IDENTIFIER`). |
| `bluesky-app-password` | No | | Bluesky App Password stored in GitHub Secrets (`BLUESKY_APP_PASSWORD`). |
| `bluesky-service-url` | No | `https://bsky.social` | Optional Bluesky PDS service URL (`BLUESKY_SERVICE_URL`). |
| `slack-user-token` | No | | Slack User OAuth Token with `users.profile:write` scope stored in GitHub Secrets (`SLACK_USER_TOKEN`). |
| `discord-bot-token` | No | | [Discord bot token](../providers/discord.md) stored in GitHub Secrets (`DISCORD_BOT_TOKEN`). |
| `config` | No | `avash.toml` | Path to the TOML configuration file. |
| `avatar-dir` | No | `./avatars` | Path to the directory containing avatar images. |
| `targets` | No | `""` | Comma-separated target providers (overrides `targets` in `avash.toml`). |
| `dry-run` | No | `false` | Set to `"true"` to verify matching without modifying target providers. |

## Discord Bot

To update only the Discord bot, configure the action with these inputs.

```yml
with:
  discord-bot-token: ${{ secrets.DISCORD_BOT_TOKEN }}
  targets: discord
```

## Workflow Example

```yml
name: avash run
on:
  schedule:
    - cron: '0 0 * * *'
      timezone: Asia/Seoul
  workflow_dispatch:

jobs:
  shift:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: gymynnym/avash@v0.2.2
        with:
          gravatar-access-token: ${{ secrets.GRAVATAR_ACCESS_TOKEN }}
          gravatar-email: ${{ secrets.GRAVATAR_EMAIL }}
          bluesky-identifier: ${{ secrets.BLUESKY_IDENTIFIER }}
          bluesky-app-password: ${{ secrets.BLUESKY_APP_PASSWORD }}
          slack-user-token: ${{ secrets.SLACK_USER_TOKEN }}
          discord-bot-token: ${{ secrets.DISCORD_BOT_TOKEN }}
          config: avash.toml
          avatar-dir: ./avatars
```
