# avash

[🇺🇸 English](../README.md) / [🇰🇷 한국어](README.ko-KR.md)

## 목차

- [개요](#개요)
- [설치](#설치)
- [빠른 시작](#빠른-시작)
- [GitHub Action](#github-action)
- [이벤트](#이벤트)
- [빌드 및 실행](#빌드-및-실행)
- [코드 기여](#코드-기여)
- [라이선스](#라이선스)

| holiday(christmas) | weather(rain) | weather(snow) | weather(cloudy) |
| :---: | :---: | :---: | :---: |
| <img src="screenshots/example-christmas.png" width="180" alt="holiday(christmas)"> | <img src="screenshots/example-rain.png" width="180" alt="weather(rain)"> | <img src="screenshots/example-snow.png" width="180" alt="weather(snow)"> | <img src="screenshots/example-cloudy.png" width="180" alt="weather(cloudy)"> |

실제 실행 중인 모습은 [gymynnym/gymynnym](https://github.com/gymynnym/gymynnym/actions/workflows/update-avatar.yml)에서 확인할 수 있습니다.

## 개요

`avash`(`(ava)tar + (sh)ifter`)는 설정한 이벤트에 따라 지원하는 provider([Gravatar](features/providers/gravatar.ko-KR.md), [Bluesky](features/providers/bluesky.ko-KR.md), [Slack](features/providers/slack.ko-KR.md), [Discord Bot](features/providers/discord.ko-KR.md))의 아바타를 자동으로 전환하는 Go CLI 프로그램 및 GitHub Action입니다.

- [**단일 TOML 설정**](features/config/toml.ko-KR.md): 하나의 파일에서 이벤트 활성화, 우선순위, 대상 provider, 허용 조건을 관리합니다.
- [**동시 정보 수집**](features/events/priority.ko-KR.md): 우선순위 평가 전에 날씨와 공휴일 같은 외부 데이터를 고루틴으로 동시에 불러옵니다.
- [**다중 provider 동기화**](features/providers/_index.ko-KR.md): 선택한 대상 provider를 병렬로 업데이트하며 중복 감지를 지원하는 provider에서는 같은 이미지의 업로드를 건너뜁니다.
- [**아바타 자동 생성**](features/cli/generate.ko-KR.md): 기본 아바타 이미지 위에 `--overlay-dir`의 투명 오버레이 이미지를 합성해 현재 설정에 필요한 `./avatars` 이미지를 일괄 생성합니다.
- [**단일 명령 직접 적용**](features/cli/set.ko-KR.md): 이벤트 설정 없이 지정한 이미지 한 장을 선택한 대상에 즉시 반영합니다(`avash set new-avatar.png -t gravatar,bluesky,slack,discord`).

## 설치

```sh
# homebrew
brew install gymynnym/tap/avash
# scoop
scoop bucket add gymynnym https://github.com/gymynnym/scoop-bucket
scoop install gymynnym/avash
```

## 빠른 시작

### 1. [provider](features/providers/_index.ko-KR.md) 인증 준비

<details>
<summary><strong>Gravatar</strong></summary>

[Gravatar 개발자 대시보드](https://gravatar.com/developers/new-application)에서 앱을 생성하고 Redirect URL에 `http://127.0.0.1:8787/callback`을 추가한 뒤 [`avash auth`](features/cli/auth.ko-KR.md)로 토큰을 발급받습니다.

![Gravatar 새 애플리케이션 생성 화면](screenshots/gravatar-create-application.png)

![Gravatar 애플리케이션 설정의 Redirect URLs 입력 화면](screenshots/gravatar-redirect-url.png)

```sh
GRAVATAR_CLIENT_ID=... \
GRAVATAR_CLIENT_SECRET=... \
GRAVATAR_REDIRECT_URI=http://127.0.0.1:8787/callback \
avash auth
```

</details>

<details>
<summary><strong>Bluesky</strong></summary>

[Bluesky App Passwords](https://bsky.app/settings/app-passwords)에서 **Add App Password**를 눌러(Direct Messages 권한은 체크하지 않음) 비밀번호를 복사합니다.

![Bluesky App Password 추가 화면](screenshots/bluesky-app-password.png)

</details>

<details>
<summary><strong>Slack</strong></summary>

[Slack API Apps](https://api.slack.com/apps)에서 `users.profile:write` User Token Scope로 앱을 생성해 워크스페이스에 설치한 뒤 **OAuth & Permissions**에서 **User OAuth Token**(`xoxp-...`)을 복사합니다.

![Slack 앱 권한 검토 화면](screenshots/slack-app-permissions.png)

</details>

<details>
<summary><strong>Discord Bot</strong></summary>

[Discord Bot 설정](features/providers/discord.ko-KR.md)에 따라 봇 토큰을 발급받고 `DISCORD_BOT_TOKEN` 환경변수에 지정합니다.

</details>

### 2. `avash.toml`과 [`./avatars`](features/config/avatars.ko-KR.md) 준비

`avash.toml`([예시](../examples/avash.toml))을 작성하고 이미지를 배치합니다(필요하면 [`avash generate`](features/cli/generate.ko-KR.md)로 오버레이를 합성합니다).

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
# 선택: 기본 아바타에 오버레이 합성
avash generate -b base.png -c avash.toml -a ./avatars -o ./overlays
```

### 3. 실행

[`avash run`](features/cli/run.ko-KR.md)을 실행하거나 [`avash set`](features/cli/set.ko-KR.md)으로 단일 이미지를 즉시 적용합니다.

```sh
GRAVATAR_ACCESS_TOKEN=... \
GRAVATAR_EMAIL=you@example.com \
BLUESKY_IDENTIFIER=you.bsky.social \
BLUESKY_APP_PASSWORD=... \
SLACK_USER_TOKEN=... \
DISCORD_BOT_TOKEN=... \
avash run -c avash.toml -d ./avatars

# 이벤트 없이 단일 이미지 바로 적용
avash set new-avatar.png -t gravatar,bluesky,slack,discord
```

## GitHub Action

[GitHub Action](features/action/github-action.ko-KR.md)으로 아바타 업데이트를 예약 실행합니다.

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

## 이벤트

| 이벤트 | 설명 |
| --- | --- |
| [`weather`](features/events/weather.ko-KR.md) | Open-Meteo 현재 날씨(`clear`, `cloudy`, `rain`, `snow`)를 매칭합니다. |
| [`holiday`](features/events/holiday.ko-KR.md) | Nager.Date 공휴일(`christmas`, `thanksgiving` 등)을 매칭합니다. |
| [`weekday`](features/events/calendar.ko-KR.md#요일-weekday) | 현재 요일(`sun`부터 `sat`)을 매칭합니다. |
| [`month`](features/events/calendar.ko-KR.md#월-month) | 현재 월(`jan`부터 `dec`)을 매칭합니다. |
| [`leap_day`](features/events/calendar.ko-KR.md#윤일-leap_day) | 2월 29일(`leap_day`) 또는 윤년 전체(`leap_year`)를 매칭합니다. |
| [`date`](features/events/calendar.ko-KR.md#특정-날짜-date) | 설정한 시간대 기준으로 특정 날짜(`YYYY-MM-DD`)나 매년 반복 날짜(`MM-DD`)를 매칭합니다. |
| [`season`](features/events/calendar.ko-KR.md#계절-season) | 현재 계절을 계속 유지(`always`)하거나 계절 시작일(`change`: 3/1, 6/1, 9/1, 12/1)에만 매칭합니다. |
| [`moon_phase`](features/events/calendar.ko-KR.md#달의-위상-moon_phase) | 현지 정오 기준으로 달의 위상(`new_moon`, `full_moon` 등)을 계산해 매칭합니다. |
| [`random`](features/events/random.ko-KR.md) | 허용 목록 또는 `random/` 디렉토리에서 무작위로 아바타를 선택합니다. |

## 빌드 및 실행

[mise](https://mise.jdx.dev/getting-started.html)를 설치한 뒤 저장소 루트에서 바이너리를 빌드합니다.

```sh
mise trust
mise install
mise run build
```

`./target/avash run -c avash.toml -d ./avatars`로 실행합니다. 패키지 구조와 기능 문서 목록은 [아키텍처](ARCHITECTURE.ko-KR.md)를 참고하세요.

## 코드 기여

개발 환경 구성, 검증 명령, PR 절차는 [코드 기여 가이드](CONTRIBUTING.ko-KR.md)를 참고하세요.

## 라이선스

[Apache License 2.0](../LICENSE)에 따라 배포됩니다.
