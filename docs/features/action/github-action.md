# GitHub Action Usage

[🇺🇸 English](github-action.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](github-action.ko-KR.md)

The repository root [action.yml](../../../action.yml) defines a composite GitHub Action that builds and runs [`avash run`](../cli/run.md) against your repository's configuration and avatar directory.

## Inputs

| Input | Required | Default | Description |
| --- | --- | --- | --- |
| `access-token` | Yes | | Gravatar OAuth2 access token stored in GitHub Secrets. |
| `email` | Yes | | Gravatar account email address (hashed automatically with SHA-256). |
| `config` | No | `avash.toml` | Path to the TOML configuration file. |
| `avatar-dir` | No | `./avatars` | Path to the directory containing avatar images. |
| `targets` | No | `""` | Comma-separated target providers (overrides `targets` in `avash.toml`). |
| `dry-run` | No | `false` | Set to `"true"` to verify matching without modifying target providers. |

## Workflow Example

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
