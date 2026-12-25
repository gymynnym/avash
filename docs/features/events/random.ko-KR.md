# 랜덤 이벤트

[🇺🇸 English](random.md) / [🇰🇷 한국어](random.ko-KR.md)

`random`은 `crypto/rand`를 사용해 후보 아바타 이미지 중 하나를 균등 확률로 무작위 선택한다.

## 설정

```toml
[event.random]
allowed = ["avatar-a", "avatar-b"]
```

- `allowed`를 지정하면 `<avatar-dir>/random/`에 실제 파일이 존재하는 지정 키 중에서만 선택한다.
- `allowed`를 생략하면 `<avatar-dir>/random/` 안의 지원하는 모든 이미지 파일을 탐색해 무작위로 하나를 선택한다.
