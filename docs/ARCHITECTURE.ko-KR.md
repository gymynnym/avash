# avash 아키텍처

[🇺🇸 English](ARCHITECTURE.md) / [🇰🇷 한국어](ARCHITECTURE.ko-KR.md)

`avash`는 이벤트 규칙을 평가하고 설정한 대상 provider의 활성 아바타를 동기화하는 Go CLI 프로그램 및 Composite GitHub Action이다.

## 폴더 구조

- `cmd/avash/`: CLI 실행 진입점
- `internal/`: 외부 import가 차단된 내부 패키지 모음
  - `api/bluesky/`: Bluesky AT Protocol XRPC HTTP 클라이언트
  - `api/discord/`: Discord 봇 아바타 변경 HTTP 클라이언트
  - `api/gravatar/`: Gravatar REST API v3 및 WordPress.com OAuth2 HTTP 클라이언트
  - `api/holiday/`: Nager.Date 공휴일 API 클라이언트
  - `api/openmeteo/`: Open-Meteo 현재 날씨 API 클라이언트
  - `api/slack/`: Slack Web API(`users.setPhoto`) HTTP 클라이언트
  - `avatar/`: 아바타 이미지 파일 탐색 및 SHA-256 지문 태그 생성
  - `cli/`: 서브커맨드 파싱(`run`, `set`, `generate`, `auth`), 대상 provider 해석과 실행 흐름
  - `config/`: 단일 TOML 설정 로드, 정규화와 무결성 검증
  - `event/`: 고루틴 동시 정보 수집, 우선순위 엔진과 이벤트 구현체
  - `generate/`: 투명 오버레이 탐색, Catmull-Rom 리사이즈와 알파 합성
  - `gravatar/`: Gravatar 아바타 중복 변경 방지 및 동기화 서비스
  - `provider/`: 대상 provider 인터페이스, 레지스트리, 자격증명 자동 감지와 병렬 동기화
- `examples/`: 예시 `avash.toml` 설정 파일과 투명 오버레이 에셋(`overlays/`)
- `scripts/hooks/`: `mise`와 Lefthook이 실행하는 저장소 검증 스크립트
- `docs/`: 프로젝트 문서
  - `features/`: 기능별 상세 문서
  - `development/`: 개발 환경, 검증, CI와 릴리스 문서
  - `screenshots/`: 문서에서 참조하는 설정 스크린샷
- `action.yml`: Composite GitHub Action 정의

각 문서 폴더의 `_index.md`는 제목, 언어 이동, 한 줄 설명과 해당 폴더의 세부 문서 링크만 제공하는 인덱스 역할을 수행한다.

## 기능

| 한글 기능명 | 영문 기능명 | 설명 |
| --- | --- | --- |
| CLI | [CLI](features/cli/_index.ko-KR.md) | 이벤트 기반 업데이트(`run`), 직접 이미지 적용(`set`), 투명 오버레이 합성(`generate`), 1회성 OAuth2 토큰 발급(`auth`)을 실행한다. |
| 설정 | [Configuration](features/config/_index.ko-KR.md) | `avash.toml` 설정 스키마와 아바타 이미지 디렉토리 규칙을 정의한다. |
| 이벤트 | [Events](features/events/_index.ko-KR.md) | 날씨, 공휴일, 요일, 월, 윤일, 특정 날짜, 계절, 달의 위상, 랜덤 이벤트를 우선순위 순으로 평가한다. |
| Provider | [Providers](features/providers/_index.ko-KR.md) | 지원하는 대상 provider(`gravatar`, `bluesky`, `slack`, `discord`)에 아바타를 동기화한다. |
| GitHub Action | [GitHub Action](features/action/_index.ko-KR.md) | GitHub Actions 워크플로우에서 아바타 전환을 예약 실행한다. |

## 개발

[개발 문서](development/_index.ko-KR.md)에서 환경 준비, 린트, 포맷, 테스트, 취약점 감사, CI, 릴리스와 Git 훅을 설명한다.
