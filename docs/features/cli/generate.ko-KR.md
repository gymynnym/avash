# Generate 커맨드

[🇺🇸 English](generate.md) / [🇰🇷 한국어](generate.ko-KR.md)

`avash generate`는 기본 아바타 이미지 위에 `--overlay-dir`의 투명 오버레이 이미지 파일을 합성해 [avash.toml](../config/toml.ko-KR.md)에 활성화된 이벤트의 PNG 파일을 생성한다.

## 플래그

| 플래그 | 기본값 | 설명 |
| --- | --- | --- |
| `-b`, `--base` | `avash.toml`의 `generate.base` 또는 `default_avatar` | 바탕이 되는 기본 아바타 이미지 경로(PNG, JPEG, WebP, AVIF, GIF 지원). 플래그나 설정 중 한 곳에 필수로 지정한다. |
| `-c`, `--config-file` | `avash.toml` | [TOML 설정 파일](../config/toml.ko-KR.md) 경로. |
| `-a`, `--avatar-dir` | `./avatars` | `<event>/<key>.png` 결과 파일을 저장할 출력 디렉토리(`-d` 별칭도 지원). |
| `-o`, `--overlay-dir` | `generate.overlay_dir` 또는 `./overlays` | 투명 오버레이 이미지 디렉토리(`<overlay-dir>/<event>/<key>.<ext>`). |
| `-f`, `--force` | `false` | 기존 아바타 파일을 건너뛰지 않고 덮어쓴다. |
| `--dry-run` | `false` | 파일을 생성하지 않고 대상 목록과 매칭된 오버레이 파일 경로만 출력한다. |

## 생성 대상 결정

`event.priority`에 포함되고 활성화된 이벤트만 평가 대상으로 수집한다.

- `weather`: `allowed` 키 목록, 생략 시 `clear`, `cloudy`, `rain`, `snow`.
- `holiday`: `allowed` 키 목록, 생략 시 `<overlay-dir>/holiday/`의 파일 키.
- `weekday`: `allowed` 키 목록, 생략 시 `sun`부터 `sat`.
- `month`: `allowed` 키 목록, 생략 시 `jan`부터 `dec`.
- `leap_day`: `allowed` 키 목록, 생략 시 `leap_day`, `leap_year`.
- `date`: `allowed`에 지정한 날짜 키(`YYYY-MM-DD`, `MM-DD`).
- `season`: `allowed` 키 목록, 생략 시 `spring`, `summer`, `autumn`, `winter`.
- `moon_phase`: `allowed` 키 목록, 생략 시 모든 [달의 위상 키](../events/calendar.ko-KR.md#달의-위상-moon_phase).
- `random`: `allowed` 키 목록, 생략 시 `<overlay-dir>/random/`의 파일 키.

## 오버레이 탐색과 합성

1. `<overlay-dir>/<event>/<key>.<ext>`(`.png`, `.jpg`, `.jpeg`, `.webp`, `.avif`, `.gif`)에서 오버레이 파일을 탐색한다. 망가 풍 투명 오버레이 예시는 [examples/overlays](../../../examples/overlays)(`weather`, `holiday`, `season`)를 참고한다.
2. `--overlay-dir`에 대응하는 오버레이 파일이 존재하는 대상만 합성하며, 오버레이 파일이 없는 대상은 파일을 생성하지 않고 `skipped (no overlay)`로 보고한다.
3. 기본 아바타와 해상도가 다른 오버레이는 Catmull-Rom 보간으로 크기를 맞춘 뒤 Porter-Duff Source-Over 알파 블렌딩으로 위 레이어에 합성하고 [`<avatar-dir>`](../config/avatars.ko-KR.md) 아래 PNG로 저장한다.
