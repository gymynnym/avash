# Run 커맨드

[🇺🇸 English](run.md) / [🇰🇷 한국어](run.ko-KR.md)

`avash run`은 환경변수와 설정 파일을 검증한 뒤 외부 이벤트 정보를 고루틴으로 동시에 조회하고, 가장 높은 우선순위로 일치한 이벤트의 아바타를 중복 변경 없이 Gravatar에 반영한다.

## 필요 환경변수

| 환경변수 | 설명 |
| --- | --- |
| `GRAVATAR_ACCESS_TOKEN` | [`avash auth`](auth.ko-KR.md)로 발급받은 Gravatar OAuth2 Bearer 토큰. |
| `GRAVATAR_EMAIL` | Gravatar 계정 이메일 주소(내부에서 자동으로 앞뒤 공백 제거, 소문자 변환 후 SHA-256 해시로 변환). |

## 플래그

| 플래그 | 기본값 | 설명 |
| --- | --- | --- |
| `-c`, `--config-file` | `avash.toml` | [TOML 설정 파일](../config/toml.ko-KR.md) 경로. |
| `-d`, `--avatar-dir` | `./avatars` | [아바타 이미지 디렉토리](../config/avatars.ko-KR.md) 경로. |
| `-t`, `--target` | `avash.toml`의 `targets` | 쉼표로 구분한 대상 provider 목록(`avash.toml`의 `targets`를 재정의하며, `-t ""`를 전달하면 전송을 건너뛴다). |
| `--dry-run` | `false` | provider를 수정하지 않고 일치한 이벤트, 이미지 경로와 대상 provider만 출력한다. |

## 동작 과정

1. TOML 설정 파일을 불러와 무결성을 검사하고 `-t` / `--target`, `avash.toml`의 `targets`, 또는 자격증명이 설정된 provider 자동 감지 순서로 대상 provider를 결정한다(`targets = []`이면 업데이트하지 않고 종료한다).
2. 결정된 모든 대상 provider의 필수 환경변수(`gravatar`의 경우 `GRAVATAR_ACCESS_TOKEN`과 `GRAVATAR_EMAIL`) 무결성을 검사한다.
3. `event.priority`에 포함된 활성 이벤트 중 외부 조회가 필요한 이벤트([`weather`](../events/weather.ko-KR.md), [`holiday`](../events/holiday.ko-KR.md) 등)의 데이터를 고루틴으로 동시에 불러온다.
4. `event.priority` 순서대로 활성 이벤트를 탐색해 조건과 로컬 아바타 파일이 모두 일치하는 첫 번째 이벤트를 선택한다. 일치하는 이벤트가 없을 때 [avash.toml](../config/toml.ko-KR.md)에 `default_avatar`가 지정되어 있으면 해당 기본 아바타를 적용하고, 지정되어 있지 않으면 변경하지 않고 종료한다.
5. 결정된 모든 대상 provider에 선택된 이미지를 병렬로 동기화한다. `gravatar`는 중복 변경을 방지하기 위해 `GET /v3/me/avatars?selected_email_hash=<EMAIL_HASH>` 응답을 조회한다.
   - `avash:<event>/<key>:<sha256-prefix>` 태그가 붙은 아바타가 이미 `selected` 상태이면 변경을 건너뛰고 종료한다.
   - 같은 태그의 아바타가 이미 업로드되어 있지만 비활성 상태이면 `POST /v3/me/avatars/{imageId}/email`로 기존 아바타를 활성화한다.
   - 일치하는 아바타가 없으면 `POST /v3/me/avatars?selected_email_hash=<EMAIL_HASH>&select_avatar=true`로 업로드하고 `PATCH /v3/me/avatars/{imageId}`로 태그를 저장한다.
6. 변경 여부를 로그에 출력하고 프로그램을 종료한다.
