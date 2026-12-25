# 릴리스

[🇺🇸 English](release.md) / [🇰🇷 한국어](release.ko-KR.md)

`v*` 패턴의 버전 태그를 푸시하면 [릴리스 워크플로우](../../.github/workflows/release.yml)가 실행된다.

## 릴리스 산출물

워크플로우는 Linux, macOS, Windows의 `amd64`와 `arm64`용 정적 바이너리(`CGO_ENABLED=0`)를 크로스 컴파일하고, `main.version`에 Git 태그를 주입하며, `checksums.txt`를 생성해 자동 릴리스 노트와 함께 GitHub Release로 게시한다.
