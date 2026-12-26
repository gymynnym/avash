# Gravatar Provider

[🇺🇸 English](gravatar.md) / [🇰🇷 한국어](gravatar.ko-KR.md)

대상 이름: `gravatar`

Gravatar REST API v3를 호출해 지정한 이메일 계정의 활성 아바타를 동기화한다.

## 환경변수

| 환경변수 | 필수 여부 | 설명 |
| --- | --- | --- |
| `GRAVATAR_ACCESS_TOKEN` | 예 | [`avash auth`](../cli/auth.ko-KR.md)로 발급받은 Gravatar OAuth2 Bearer 토큰. |
| `GRAVATAR_EMAIL` | 예 | Gravatar 계정 이메일 주소(내부에서 앞뒤 공백 제거, 소문자 변환 후 SHA-256 해시로 변환). |

## 동기화 동작

1. `GET /v3/me/avatars?selected_email_hash=<EMAIL_HASH>` 응답으로 기존 아바타 목록을 조회한다.
2. `alt_text`에 기록된 `avash:<event>/<key>:<sha256-prefix>` 태그와 일치하는 항목을 비교한다.
   - 일치하는 아바타가 이미 `selected` 상태이면 변경을 건너뛰고 `unchanged`를 출력한다.
   - 일치하는 아바타가 업로드되어 있지만 비활성 상태이면 `POST /v3/me/avatars/{imageId}/email`로 기존 아바타를 활성화한다.
   - 일치하는 아바타가 없으면 `POST /v3/me/avatars?selected_email_hash=<EMAIL_HASH>&select_avatar=true`로 업로드하고 `PATCH /v3/me/avatars/{imageId}`로 태그를 저장한다.
