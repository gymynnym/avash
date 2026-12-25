# Development Environment Setup

[🇺🇸 English](setup.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](setup.ko-KR.md)

Tool versions are managed in [mise.toml](../../mise.toml). Run all commands from the repository root unless noted otherwise.

```sh
mise trust
mise install
mise exec -- lefthook install
mise run build
```

Run the standard repository checks after making changes:

```sh
mise run format:check
mise run lint
mise run test
mise run audit
```

See [Verification Checks and CI](checks.md) for details on each check and Git hook.
