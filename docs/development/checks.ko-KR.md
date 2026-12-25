# 검증 작업과 CI

[🇺🇸 English](checks.md) / [🇰🇷 한국어](checks.ko-KR.md)

포맷, 린트, 테스트, 취약점 감사와 Git 훅은 [mise.toml](../../mise.toml)과 [lefthook.yml](../../lefthook.yml)에 연결되어 있다.

## 로컬 검사

- `mise run format:check` / `mise run format:write`: 루트 Go 모듈과 `scripts/hooks`에 `gofmt -s` 형식을 검증하거나 적용한다.
- `mise run lint`: [.golangci.yml](../../.golangci.yml) 설정으로 두 Go 모듈에 `golangci-lint`를 실행하고 [저장소 훅 스크립트](../../scripts/hooks/README.ko-KR.md)(`markdown-hyperlinks`, `markdown-index`, `cjk`)를 검증한다.
- `mise run test`: 루트 모듈과 `scripts/hooks`에서 `go test -race ./...`를 실행한다.
- `mise run audit`: 두 모듈에 `govulncheck ./...`를 실행한다.

## Git 훅

- **pre-commit**(병렬 실행): `repo:gitleaks:lint`([.gitleaks.toml](../../.gitleaks.toml) 사용), `repo:cjk:lint`, `docs:markdown-hyperlinks:lint`, `docs:markdown-index:lint`, `format:check`.
- **pre-push**(병렬 실행): `repo:branch-name:lint`(`origin` 푸시 시 `master`, `release/vX.Y[.Z]`, `(feature|fix|perf|hotfix|docs|chore|refactor|ci|build|test)/<slug>`만 허용), `lint`, `test`, `audit`.

## 지속적 통합

[CI 워크플로우](../../.github/workflows/ci.yml)는 [공통 준비 액션](../../.github/actions/setup/action.yml)을 사용해 `audit`, `format:check`, `lint`(Gitleaks PR 커밋 비밀정보 스캔 포함), `test` 작업을 실행한다. [PR 정책 워크플로우](../../.github/workflows/pr-policy.yml)는 fast-forward 선형 이력과 최신 커밋의 CI 통과 후 승인 규칙을 강제한다.
