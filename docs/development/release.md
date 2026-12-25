# Releases

[🇺🇸 English](release.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](release.ko-KR.md)

Pushing a version tag matching `v*` triggers the [release workflow](../../.github/workflows/release.yml).

## Release Artifacts

The workflow cross-compiles static binaries (`CGO_ENABLED=0`) for Linux, macOS, and Windows on `amd64` and `arm64`, embeds the Git tag into `main.version`, computes `checksums.txt`, and publishes a GitHub Release with generated release notes.
