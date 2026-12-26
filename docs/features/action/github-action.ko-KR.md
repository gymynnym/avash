# GitHub Action 사용법

[🇺🇸 English](github-action.md) / [🇰🇷 한국어](github-action.ko-KR.md)

저장소 루트의 [action.yml](../../../action.yml)은 사용자 저장소의 설정 파일과 아바타 디렉토리를 대상으로 [`avash run`](../cli/run.ko-KR.md)을 빌드하고 실행하는 Composite GitHub Action을 정의한다.

## 입력값

| 입력값 | 필수 여부 | 기본값 | 설명 |
| --- | --- | --- | --- |
| `access-token` | 예 | | GitHub Secrets에 저장한 Gravatar OAuth2 액세스 토큰. |
| `email` | 예 | | Gravatar 계정 이메일 주소(내부에서 자동으로 SHA-256 해시 변환). |
| `config` | 아니요 | `avash.toml` | TOML 설정 파일 경로. |
| `avatar-dir` | 아니요 | `./avatars` | 아바타 이미지 디렉토리 경로. |
| `targets` | 아니요 | `""` | 쉼표로 구분한 대상 provider 목록(`avash.toml`의 `targets`를 재정의). |
| `dry-run` | 아니요 | `false` | `"true"`로 지정하면 provider를 수정하지 않고 매칭 결과만 확인한다. |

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
      - uses: gymynnym/avash@v0.1.1
        with:
          access-token: ${{ secrets.GRAVATAR_ACCESS_TOKEN }}
          email: ${{ secrets.GRAVATAR_EMAIL }}
          config: avash.toml
          avatar-dir: ./avatars
```
