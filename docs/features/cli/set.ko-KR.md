# Set 커맨드

[🇺🇸 English](set.md) / [🇰🇷 한국어](set.ko-KR.md)

`avash set <image-path>`는 이벤트 평가 없이 지정한 이미지 파일로 선택된 대상 [provider](../providers/_index.ko-KR.md)의 아바타를 즉시 일괄 업데이트한다.

## 플래그

| 플래그 | 기본값 | 설명 |
| --- | --- | --- |
| `-c`, `--config-file` | `avash.toml`(생략 시 선택) | `targets`를 읽을 [TOML 설정 파일](../config/toml.ko-KR.md) 경로. 플래그를 명시한 경우에만 파일 존재를 필수로 검사한다. |
| `-t`, `--target` | `avash.toml`의 `targets` | 쉼표로 구분한 대상 provider 목록(`avash.toml`의 `targets`를 재정의하며, `-t ""`를 전달하면 전송을 건너뛴다). |
| `--dry-run` | `false` | provider를 수정하지 않고 이미지 파일과 선택된 대상 provider만 검증해 출력한다. |

## 사용 예시

```sh
# 환경변수에 설정된 provider를 자동으로 감지해 업데이트
GRAVATAR_ACCESS_TOKEN=... \
GRAVATAR_EMAIL=you@example.com \
avash set new-avatar.png

# 명령줄에서 대상을 직접 지정(플래그는 파일 경로 앞뒤 어디에나 배치 가능)
avash set new-avatar.png -t gravatar,bluesky,slack,discord

# avash.toml에 정의한 targets 사용
avash set -c avash.toml new-avatar.png
```

## 동작 과정

1. `-t` / `--target` 플래그, `avash.toml`의 `targets`(파일이 존재하고 정의된 경우), 자격증명 환경변수가 설정된 provider 자동 감지 순서로 대상 provider를 결정한다.
2. 결정된 대상 목록이 비어 있으면(`targets = []` 또는 `-t ""`) 외부 API를 호출하지 않고 정상 종료한다.
3. 선택된 모든 provider의 필수 환경변수를 검증하고, `<image-path>`를 읽어 SHA-256 중복 방지 태그(`avash:set/<name>:<sha256-prefix>`)를 생성한다.
4. 모든 대상 provider에 아바타를 병렬로 동기화하고 provider별 결과를 출력한다.
