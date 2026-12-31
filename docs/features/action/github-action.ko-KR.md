# GitHub Action 사용법

[🇺🇸 English](github-action.md) / [🇰🇷 한국어](github-action.ko-KR.md)

저장소 루트의 [action.yml](../../../action.yml)은 사용자 저장소의 설정 파일과 아바타 디렉토리를 대상으로 [`avash run`](../cli/run.ko-KR.md)을 빌드하고 실행하는 Composite GitHub Action을 정의한다.

## 입력값

업데이트할 [provider](../providers/_index.ko-KR.md)에 해당하는 인증 입력값을 전달한다.

| 입력값 | 필수 여부 | 기본값 | 설명 |
| --- | --- | --- | --- |
| `gravatar-access-token` | 아니요 | | GitHub Secrets에 저장한 Gravatar OAuth2 액세스 토큰(`GRAVATAR_ACCESS_TOKEN`). |
| `gravatar-email` | 아니요 | | Gravatar 계정 이메일 주소(`GRAVATAR_EMAIL`). |
| `bluesky-identifier` | 아니요 | | Bluesky 핸들 또는 DID(`BLUESKY_IDENTIFIER`). |
| `bluesky-app-password` | 아니요 | | GitHub Secrets에 저장한 Bluesky App Password(`BLUESKY_APP_PASSWORD`). |
| `bluesky-service-url` | 아니요 | `https://bsky.social` | 자체 호스팅 Bluesky PDS 서비스 URL(`BLUESKY_SERVICE_URL`). |
| `slack-user-token` | 아니요 | | GitHub Secrets에 저장한 `users.profile:write` 권한 Slack User OAuth Token(`SLACK_USER_TOKEN`). |
| `discord-bot-token` | 아니요 | | GitHub Secrets에 저장한 [Discord 봇 토큰](../providers/discord.ko-KR.md) (`DISCORD_BOT_TOKEN`). |
| `config` | 아니요 | `avash.toml` | TOML 설정 파일 경로. |
| `avatar-dir` | 아니요 | `./avatars` | 아바타 이미지 디렉토리 경로. |
| `targets` | 아니요 | `""` | 쉼표로 구분한 대상 provider 목록(`avash.toml`의 `targets`를 재정의). |
| `dry-run` | 아니요 | `false` | `"true"`로 지정하면 provider를 수정하지 않고 매칭 결과만 확인한다. |

## Discord 봇

Discord 봇만 업데이트하려면 다음 입력값을 지정한다.

```yml
with:
  discord-bot-token: ${{ secrets.DISCORD_BOT_TOKEN }}
  targets: discord
```

## 워크플로우 예시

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
