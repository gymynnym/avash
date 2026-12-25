# 날짜 기반 이벤트

[🇺🇸 English](calendar.md) / [🇰🇷 한국어](calendar.ko-KR.md)

날짜 기반 이벤트는 외부 HTTP 요청 없이 이벤트별 `timezone`, 최상위 `timezone`, `UTC` 순서로 결정된 시간대 기준으로 오늘 날짜를 평가한다.

## 요일 (weekday)

```toml
[event.weekday]
allowed = ["mon", "fri"]
timezone = "Asia/Seoul"
```

- 지원 키: `sun`, `mon`, `tue`, `wed`, `thu`, `fri`, `sat`.
- `allowed`를 생략하면 모든 요일을 허용한다.

## 특정 날짜 (date)

```toml
[event.date]
allowed = ["2026-12-25", "12-25"]
timezone = "Asia/Seoul"
```

- `allowed`는 필수이며 특정 연도 날짜(`YYYY-MM-DD`)와 매년 반복 날짜(`MM-DD`)를 모두 지원한다.
- 두 형식이 모두 오늘과 일치하면 `YYYY-MM-DD`가 `MM-DD`보다 우선한다.

## 계절 (season)

```toml
[event.season]
mode = "always"
allowed = ["spring", "summer", "autumn", "winter"]
timezone = "Asia/Seoul"
```

- 기상 계절 기준으로 `spring`(3월부터 5월), `summer`(6월부터 8월), `autumn`(9월부터 11월), `winter`(12월부터 2월)을 판별한다.
- `mode = "always"`(기본값)는 현재 계절 동안 계속 매칭된다.
- `mode = "change"`는 계절이 바뀌는 날(3월 1일, 6월 1일, 9월 1일, 12월 1일)에만 매칭된다.
