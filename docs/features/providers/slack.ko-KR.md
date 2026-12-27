# Slack Provider

[🇺🇸 English](slack.md) / [🇰🇷 한국어](slack.ko-KR.md)

대상 이름: `slack`

User OAuth Token으로 Slack Web API(`users.setPhoto`)를 호출해 Slack 워크스페이스 계정의 프로필 사진을 동기화한다.

## User OAuth Token 발급

1. [Slack API Apps](https://api.slack.com/apps)에서 대상 워크스페이스용 앱을 생성하고 **User Token Scopes**(Bot Token Scopes가 아님)에 `users.profile:write` 권한을 추가한다.
2. 워크스페이스에 앱을 설치(**Create and Install** 또는 **Install to Workspace**)한 뒤 **OAuth & Permissions**에서 **User OAuth Token**(`xoxp-...`)을 복사한다.

![Slack 앱 권한 검토 화면](../../screenshots/slack-app-permissions.png)

## 환경변수

| 환경변수 | 필수 여부 | 설명 |
| --- | --- | --- |
| `SLACK_USER_TOKEN` | 예 | `users.profile:write` 권한이 부여된 Slack User OAuth Token(`xoxp-...`). Slack은 `users.setPhoto` 호출을 사용자 토큰으로만 허용하므로 Bot 토큰(`xoxb-...`)은 거부한다. |

## 동기화 동작

1. 아바타 이미지가 Slack이 지원하는 형식(`image/png`, `image/jpeg`, `image/gif`)인지 확인하고, `.webp`나 `.avif` 형식은 업로드 전에 자동으로 PNG로 변환한다.
2. `Authorization: Bearer <SLACK_USER_TOKEN>` 헤더와 함께 `POST https://slack.com/api/users.setPhoto`에 `multipart/form-data`(`image` 필드)로 업로드하고 응답의 `avatar_hash`를 `image_id`로 출력한다.
3. Slack은 업로드마다 이미지를 재인코딩하고 새 `avatar_hash`를 부여하며 별도 메타데이터를 저장하지 않으므로, 동기화 시 선택된 이미지를 바로 업로드한다.
