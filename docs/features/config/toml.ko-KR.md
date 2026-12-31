# TOML 설정

[🇺🇸 English](toml.md) / [🇰🇷 한국어](toml.ko-KR.md)

`avash`는 모든 이벤트 규칙을 단일 TOML 파일(기본값: `avash.toml`, 예시: [examples/avash.toml](../../../examples/avash.toml))에서 읽는다.

## 활성화 규칙

- `[event.<name>]` 테이블을 명시하면 `enabled`의 기본값은 `true`다.
- `[event.<name>]` 테이블을 생략하면 해당 이벤트는 비활성화(`false`)된다.
- 선언한 테이블에 `enabled = false`를 명시하면 설정을 지우지 않고 이벤트를 끌 수 있다.
- 정의되지 않은 TOML 키가 포함되면 API 호출 전에 무결성 검사에서 오류를 반환해 오타를 차단한다.

## 최상위 및 이벤트 스키마

```toml
timezone = "Asia/Seoul"
default_avatar = "default.png"
targets = ["gravatar", "bluesky", "slack", "discord"]

[generate]
base = "default.png"
overlay_dir = "./overlays"

[event]
priority = ["weather", "holiday", "date", "leap_day", "weekday", "month", "season", "moon_phase", "random"]

[event.weather]
lat = 37.5665
lon = 126.9780
allowed = ["rain", "snow"]

[event.holiday]
country = "US"
allowed = ["christmas", "thanksgiving"]
enabled = false
```

- `timezone`: 선택적 IANA 시간대 식별자(기본값 `UTC`). 날짜 기반 이벤트(`holiday`, `weekday`, `month`, `leap_day`, `date`, `season`, `moon_phase`)는 각 테이블의 `timezone`으로 개별 재정의할 수 있다.
- `default_avatar`: 일치하는 이벤트가 없을 때 [`avash run`](../cli/run.ko-KR.md)이 적용하는 선택적 기본 아바타 이미지 경로(지정 경로 또는 `--avatar-dir` 기준 상대 경로로 탐색). [`avash generate`](../cli/generate.ko-KR.md)에서 `-b`와 `generate.base`를 생략했을 때의 기본 이미지로도 활용된다.
- `targets`: 업데이트할 대상 [provider](../providers/_index.ko-KR.md) 목록(`gravatar`, `bluesky`, `slack`, `discord`). 생략하면 자격증명 환경변수가 설정된 provider를 자동으로 선택하며, `targets = []`로 명시하면 아무 provider에도 전송하지 않는다. CLI의 `-t` / `--target` 플래그로 실행 시 재정의할 수 있다.
- `generate.base` / `generate.overlay_dir`: [`avash generate`](../cli/generate.ko-KR.md)의 선택적 기본 경로이며, CLI 플래그 `-b`, `-o`가 지정되면 플래그 값이 우선한다.
- `event.priority`: [우선순위 엔진](../events/priority.ko-KR.md)이 평가할 이벤트 이름 목록. 중복이거나 지원하지 않는 이벤트 이름이 있으면 검증이 실패한다.
