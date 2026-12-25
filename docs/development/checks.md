# Verification Checks and CI

[🇺🇸 English](checks.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](checks.ko-KR.md)

Formatting, linting, testing, vulnerability auditing, and Git hooks are wired through [mise.toml](../../mise.toml) and [lefthook.yml](../../lefthook.yml).

## Local Checks

- `mise run format:check` / `mise run format:write`: enforces `gofmt -s` across the root Go module and `scripts/hooks`.
- `mise run lint`: runs `golangci-lint` (configured in [.golangci.yml](../../.golangci.yml)) on both Go modules plus the [repository hook scripts](../../scripts/hooks/README.md) (`markdown-hyperlinks`, `markdown-index`, `cjk`).
- `mise run test`: runs `go test -race ./...` for both the root module and `scripts/hooks`.
- `mise run audit`: runs `govulncheck ./...` across both modules.

## Git Hooks

- **pre-commit** (parallel): `repo:gitleaks:lint` (using [.gitleaks.toml](../../.gitleaks.toml)), `repo:cjk:lint`, `docs:markdown-hyperlinks:lint`, `docs:markdown-index:lint`, and `format:check`.
- **pre-push** (parallel): `repo:branch-name:lint` (allows `master`, `release/vX.Y[.Z]`, and `(feature|fix|perf|hotfix|docs|chore|refactor|ci|build|test)/<slug>` when pushing to `origin`), `lint`, `test`, and `audit`.

## Continuous Integration

The [CI workflow](../../.github/workflows/ci.yml) runs `audit`, `format:check`, `lint` (including PR commit secret scanning with Gitleaks), and `test` using the [shared setup action](../../.github/actions/setup/action.yml). The [PR policy workflow](../../.github/workflows/pr-policy.yml) enforces fast-forward linear history and requires approvals after CI passes on the latest commit.
