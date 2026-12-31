# avash

[🇺🇸 English](README.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](docs/README.ko-KR.md)

## Contents

- [Overview](#overview)
- [Installation](#installation)
- [Quick start](#quick-start)
- [GitHub Action](#github-action)
- [Events](#events)
- [Build and run](#build-and-run)
- [Contributing](#contributing)
- [License](#license)

| holiday(christmas) | weather(rain) | weather(snow) | weather(cloudy) |
| :---: | :---: | :---: | :---: |
| <img src="docs/screenshots/example-christmas.png" width="180" alt="holiday(christmas)"> | <img src="docs/screenshots/example-rain.png" width="180" alt="weather(rain)"> | <img src="docs/screenshots/example-snow.png" width="180" alt="weather(snow)"> | <img src="docs/screenshots/example-cloudy.png" width="180" alt="weather(cloudy)"> |

See it running live in [gymynnym/gymynnym](https://github.com/gymynnym/gymynnym/actions/workflows/update-avatar.yml).

## Overview

`avash` (`(ava)tar + (sh)ifter`) is a Go CLI program and GitHub Action that updates your avatar automatically across supported providers ([Gravatar](docs/features/providers/gravatar.md), [Bluesky](docs/features/providers/bluesky.md), [Slack](docs/features/providers/slack.md), [Discord Bot](docs/features/providers/discord.md)) based on configured events.

- [**Single TOML configuration**](docs/features/config/toml.md): enable events, define evaluation priority, select target providers, and filter allowed conditions in one file.
- [**Concurrent data fetching**](docs/features/events/priority.md): fetches external weather and holiday data concurrently in goroutines before evaluating priority order.
- [**Multi-provider synchronization**](docs/features/providers/_index.md): updates configured targets concurrently and skips duplicate uploads where supported.
- [**Avatar generation**](docs/features/cli/generate.md): composites transparent overlay images from `--overlay-dir` onto a base avatar image to populate `./avatars` for your active config.
- [**Direct one-command update**](docs/features/cli/set.md): push a single image directly to selected targets (`avash set new-avatar.png -t gravatar,bluesky,slack,discord`) without configuring events.

## Installation

```sh
# homebrew
brew install gymynnym/tap/avash
# scoop
scoop bucket add gymynnym https://github.com/gymynnym/scoop-bucket
scoop install gymynnym/avash
```

## Quick start

### 1. Prepare [provider](docs/features/providers/_index.md) credentials

<details>
<summary><strong>Gravatar</strong></summary>

Create an app at the [Gravatar Developer Dashboard](https://gravatar.com/developers/new-application), add `http://127.0.0.1:8787/callback` under Redirect URLs, and issue a token with [`avash auth`](docs/features/cli/auth.md):

![Gravatar Create New Application](docs/screenshots/gravatar-create-application.png)

![Gravatar Application Settings Redirect URLs](docs/screenshots/gravatar-redirect-url.png)

```sh
GRAVATAR_CLIENT_ID=... \
GRAVATAR_CLIENT_SECRET=... \
GRAVATAR_REDIRECT_URI=http://127.0.0.1:8787/callback \
avash auth
```

</details>

<details>
<summary><strong>Bluesky</strong></summary>

Open [Bluesky App Passwords](https://bsky.app/settings/app-passwords), click **Add App Password** (leave direct messages unchecked), and copy the generated password:

![Bluesky Add App Password](docs/screenshots/bluesky-app-password.png)

</details>

<details>
<summary><strong>Slack</strong></summary>

Create an app at [Slack API Apps](https://api.slack.com/apps) with the `users.profile:write` User Token Scope, install it to your workspace, and copy the **User OAuth Token** (`xoxp-...`) from **OAuth & Permissions**:

![Slack App Permissions Review](docs/screenshots/slack-app-permissions.png)

</details>

<details>
<summary><strong>Discord Bot</strong></summary>

Follow the [Discord Bot setup](docs/features/providers/discord.md) to obtain a bot token and set `DISCORD_BOT_TOKEN`.

</details>

### 2. Configure `avash.toml` and [`./avatars`](docs/features/config/avatars.md)

Create `avash.toml` ([example](examples/avash.toml)) and add avatar images (or generate them with [`avash generate`](docs/features/cli/generate.md)):

```toml
timezone = "Asia/Seoul"
default_avatar = "default.png"

[event]
priority = ["weather", "holiday"]

[event.weather]
allowed = ["rain", "snow"]
lat = 37.5665
lon = 126.9780

[event.holiday]
country = "US"
allowed = ["christmas"]
enabled = false
```

```sh
# Optional: composite overlays onto a base avatar
avash generate -b base.png -c avash.toml -a ./avatars -o ./overlays
```

### 3. Run

Run [`avash run`](docs/features/cli/run.md) or push a single image with [`avash set`](docs/features/cli/set.md):

```sh
GRAVATAR_ACCESS_TOKEN=... \
GRAVATAR_EMAIL=you@example.com \
BLUESKY_IDENTIFIER=you.bsky.social \
BLUESKY_APP_PASSWORD=... \
SLACK_USER_TOKEN=... \
DISCORD_BOT_TOKEN=... \
avash run -c avash.toml -d ./avatars

# Direct update without events
avash set new-avatar.png -t gravatar,bluesky,slack,discord
```

## GitHub Action

Schedule avatar updates with the [GitHub Action](docs/features/action/github-action.md):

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

## Events

| Event | Description |
| --- | --- |
| [`weather`](docs/features/events/weather.md) | Matches current weather (`clear`, `cloudy`, `rain`, `snow`) via Open-Meteo. |
| [`holiday`](docs/features/events/holiday.md) | Matches public holidays (for example `christmas`, `thanksgiving`) via Nager.Date. |
| [`weekday`](docs/features/events/calendar.md#weekday) | Matches the current day of the week (`sun` through `sat`). |
| [`month`](docs/features/events/calendar.md#month) | Matches the current month (`jan` through `dec`). |
| [`leap_day`](docs/features/events/calendar.md#leap-day) | Matches February 29 (`leap_day`) or any day in a leap year (`leap_year`). |
| [`date`](docs/features/events/calendar.md#date) | Matches exact (`YYYY-MM-DD`) or annual (`MM-DD`) dates using the configured timezone. |
| [`season`](docs/features/events/calendar.md#season) | Matches the current season continuously (`always`) or on season change dates (`change`: 3/1, 6/1, 9/1, 12/1). |
| [`moon_phase`](docs/features/events/calendar.md#moon-phase) | Matches the estimated moon phase at local noon, such as `new_moon` or `full_moon`. |
| [`random`](docs/features/events/random.md) | Selects a random avatar from configured keys or the `random/` directory. |

## Build and run

Install [mise](https://mise.jdx.dev/getting-started.html), then build the binary from the repository root:

```sh
mise trust
mise install
mise run build
```

Run `./target/avash run -c avash.toml -d ./avatars`. See [Architecture](docs/ARCHITECTURE.md) for the package layout and feature documentation map.

## Contributing

See the [contributing guide](CONTRIBUTING.md) for development setup, verification checks, and pull requests.

## License

Licensed under the [Apache License, Version 2.0](LICENSE).
