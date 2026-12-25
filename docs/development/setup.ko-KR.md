# 개발 환경 준비

[🇺🇸 English](setup.md) / [🇰🇷 한국어](setup.ko-KR.md)

개발 도구 버전은 [mise.toml](../../mise.toml)에서 관리한다. 별도 안내가 없으면 모든 명령은 저장소 루트에서 실행한다.

```sh
mise trust
mise install
mise exec -- lefthook install
mise run build
```

변경 작업을 마친 뒤 표준 검증 명령을 실행한다.

```sh
mise run format:check
mise run lint
mise run test
mise run audit
```

각 검사와 Git 훅 구성은 [검증 작업과 CI](checks.ko-KR.md)에서 확인한다.
