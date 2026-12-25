# Auth 커맨드

[🇺🇸 English](auth.md) / [🇰🇷 한국어](auth.ko-KR.md)

`avash auth`는 [`avash run`](run.ko-KR.md)과 [GitHub Action](../action/github-action.ko-KR.md)에서 사용할 `GRAVATAR_ACCESS_TOKEN`을 발급받기 위해 1회성 WordPress.com OAuth2 인증 코드 흐름을 실행한다.

## 필요 환경변수

| 환경변수 | 설명 |
| --- | --- |
| `GRAVATAR_CLIENT_ID` | [Gravatar 개발자 대시보드](https://gravatar.com/developers/new-application)에서 생성한 OAuth2 클라이언트 ID. |
| `GRAVATAR_CLIENT_SECRET` | OAuth2 클라이언트 시크릿. |
| `GRAVATAR_REDIRECT_URI` | 앱 생성 후 Gravatar 개발자 대시보드의 앱 설정 화면에서 Redirect URL로 등록한 주소(예: `http://127.0.0.1:8787/callback`). |

## 플래그

| 플래그 | 기본값 | 설명 |
| --- | --- | --- |
| `-timeout` | `5m` | 로컬 콜백 서버가 응답을 기다리는 최대 시간. |

## 인증 흐름

1. `GRAVATAR_CLIENT_ID`, `GRAVATAR_CLIENT_SECRET`, `GRAVATAR_REDIRECT_URI`의 무결성을 검사한다.
2. 무작위 CSRF `state` 값을 생성하고 `auth`, `gravatar-profile:read`, `gravatar-profile:manage` 배열 스코프를 요청하는 `https://public-api.wordpress.com/oauth2/authorize` URL을 구성한다.
3. `GRAVATAR_REDIRECT_URI`가 루프백 호스트(`127.0.0.1`, `localhost`, `::1`)이면 임시 로컬 HTTP 서버를 열어 `state`를 검증하고 `code`를 자동으로 수신한다. 루프백이 아닌 주소라면 URL을 출력하고 표준 입력으로 인증 코드를 입력받는다.
4. `https://public-api.wordpress.com/oauth2/token`에서 코드를 토큰으로 교환한 뒤 `GRAVATAR_ACCESS_TOKEN=<token>`을 출력한다.
