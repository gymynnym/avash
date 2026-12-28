# 아바타 디렉토리 구조

[🇺🇸 English](avatars.md) / [🇰🇷 한국어](avatars.ko-KR.md)

아바타 이미지는 `<avatar-dir>/<event>/<key>.<ext>` 경로에서 탐색하며 `<avatar-dir>`의 기본값은 `./avatars`이고 `-d` / `--avatar-dir` 옵션으로 변경할 수 있다.

## 경로 예시

- `./avatars/weather/rain.png`
- `./avatars/weather/snow.png`
- `./avatars/holiday/christmas.png`
- `./avatars/holiday/thanksgiving.png`
- `./avatars/weekday/mon.png`
- `./avatars/month/jan.png`
- `./avatars/leap_day/leap_day.png`
- `./avatars/leap_day/leap_year.png`
- `./avatars/date/2026-12-25.png`
- `./avatars/date/12-25.png`
- `./avatars/season/winter.png`
- `./avatars/moon_phase/full_moon.png`
- `./avatars/random/avatar-1.png`

## 지원 확장자와 해시 태그

`avash`는 `.png`, `.jpg`, `.jpeg`, `.webp`, `.avif`, `.gif` 순서로 파일을 탐색한다. 이미지를 불러올 때 SHA-256 해시를 계산해 `avash:<event>/<key>:<앞-12자리-해시>` 태그를 생성하며, [`avash run`](../cli/run.ko-KR.md)은 이 태그를 기준으로 중복 업로드를 방지하고 이미지 파일 내용이 바뀐 경우에만 새로 업로드한다.

기본 아바타 한 장과 투명 오버레이로 이 파일들을 자동 생성하려면 [`avash generate`](../cli/generate.ko-KR.md)를 사용한다.
