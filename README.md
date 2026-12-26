# avash

[🇺🇸 English](README.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](docs/README.ko-KR.md)

## Contents

- [Overview](#overview)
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

`avash` (`(ava)tar + (sh)ifter`) is a Go CLI program and GitHub Action that updates your Gravatar avatar automatically based on configured events.

- [**Single TOML configuration**](docs/features/config/toml.md): enable events, define evaluation priority, and filter allowed conditions in one file.
- [**Concurrent data fetching**](docs/features/events/priority.md): fetches external weather and holiday data concurrently in goroutines before evaluating priority order.
- [**Duplicate update prevention**](docs/features/cli/run.md): inspects `GET /v3/me/avatars?selected_email_hash=<EMAIL_HASH>` before uploading so unchanged avatars are skipped and previously uploaded avatars are reused.
- [**Avatar generation**](docs/features/cli/generate.md): composites transparent overlay images from `--overlay-dir` onto a base avatar image to populate `./avatars` for your active config.
- [**Direct one-command update**](docs/features/cli/set.md): push a single image directly to selected targets (`avash set new-avatar.png -t gravatar`) without configuring events.

## Quick start

1. Create an application at the [Gravatar Developer Dashboard](https://gravatar.com/developers/new-application), open the created application's settings to add `http://127.0.0.1:8787/callback` as a Redirect URL and copy your Client ID and Client Secret, then issue a one-time access token with [`avash auth`](docs/features/cli/auth.md):

![Gravatar Create New Application](docs/screenshots/gravatar-create-application.png)

![Gravatar Application Settings Redirect URLs](docs/screenshots/gravatar-redirect-url.png)

```sh
GRAVATAR_CLIENT_ID=... \
GRAVATAR_CLIENT_SECRET=... \
GRAVATAR_REDIRECT_URI=http://127.0.0.1:8787/callback \
avash auth
```

2. Create `avash.toml` (see [examples/avash.toml](examples/avash.toml)) and place avatar images under [`./avatars`](docs/features/config/avatars.md):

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

3. (Optional) Generate event avatars from a base image and transparent overlays with [`avash generate`](docs/features/cli/generate.md):

```sh
avash generate -b base.png -c avash.toml -a ./avatars -o ./overlays
```

4. Run [`avash run`](docs/features/cli/run.md) (or push a specific image immediately with [`avash set`](docs/features/cli/set.md)):

```sh
GRAVATAR_ACCESS_TOKEN=... \
GRAVATAR_EMAIL=you@example.com \
avash run -c avash.toml -d ./avatars

# Or set an avatar image directly without events
GRAVATAR_ACCESS_TOKEN=... \
GRAVATAR_EMAIL=you@example.com \
avash set new-avatar.png -t gravatar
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
      - uses: gymynnym/avash@v0.1.1
        with:
          access-token: ${{ secrets.GRAVATAR_ACCESS_TOKEN }}
          email: ${{ secrets.GRAVATAR_EMAIL }}
          config: avash.toml
          avatar-dir: ./avatars
```

## Events

| Event | Description |
| --- | --- |
| [`weather`](docs/features/events/weather.md) | Matches current weather (`clear`, `cloudy`, `rain`, `snow`) via Open-Meteo. |
| [`holiday`](docs/features/events/holiday.md) | Matches public holidays (for example `christmas`, `thanksgiving`) via Nager.Date. |
| [`weekday`](docs/features/events/calendar.md#weekday) | Matches the current day of the week (`sun` through `sat`). |
| [`date`](docs/features/events/calendar.md#date) | Matches exact (`YYYY-MM-DD`) or annual (`MM-DD`) dates using the configured timezone. |
| [`season`](docs/features/events/calendar.md#season) | Matches the current season continuously (`always`) or on season change dates (`change`: 3/1, 6/1, 9/1, 12/1). |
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
