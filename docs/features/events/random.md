# Random Event

[🇺🇸 English](random.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](random.ko-KR.md)

`random` picks an avatar image uniformly at random using `crypto/rand`.

## Configuration

```toml
[event.random]
allowed = ["avatar-a", "avatar-b"]
```

- When `allowed` is provided, candidates are restricted to those keys that resolve to existing files in `<avatar-dir>/random/`.
- When `allowed` is omitted, `avash` scans `<avatar-dir>/random/` for all supported image files and picks one at random.
