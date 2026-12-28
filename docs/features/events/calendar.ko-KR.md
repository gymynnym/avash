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

## 월 (month)

```toml
[event.month]
allowed = ["jan", "dec"]
timezone = "Asia/Seoul"
```

월별 키는 1월부터 순서대로 `jan`, `feb`, `mar`, `apr`, `may`, `jun`, `jul`, `aug`, `sep`, `oct`, `nov`, `dec`이다. `allowed`를 생략하면 모든 월을 허용한다.

## 윤일 (leap_day)

```toml
[event.leap_day]
allowed = ["leap_day"]
timezone = "Asia/Seoul"
```

- `leap_day`는 2월 29일에만 매칭된다. `leap_year`는 윤년의 모든 날짜에 매칭된다.
- `allowed`를 생략하면 두 키를 모두 허용한다. 2월 29일에는 목록 순서와 관계없이 `leap_day`가 우선한다. 이 키를 허용하지 않거나 이미지가 없으면 허용된 `leap_year` 이미지를 탐색한다.
- 평년에는 다음 이벤트를 평가한다.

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

## 달의 위상 (moon_phase)

```toml
[event.moon_phase]
allowed = ["new_moon", "full_moon"]
timezone = "Asia/Seoul"
```

`moon_phase`는 설정한 시간대의 오늘 정오를 기준으로 [달](https://ntrs.nasa.gov/api/citations/19890004071/downloads/19890004071.pdf#page=90)과 [태양](https://aa.usno.navy.mil/faq/sun_approx)의 황경 차이를 근사 계산하고, 45도 간격으로 구분한 위상 중 가장 가까운 위상을 선택한다. 하루 동안 같은 키를 유지하며, `full_moon`(보름달)처럼 하나의 위상이 며칠 연속으로 매칭될 수 있다.

`allowed`를 생략하면 모든 위상을 허용한다. 위상 키는 `new_moon`, `waxing_crescent`, `first_quarter`, `waxing_gibbous`, `full_moon`, `waning_gibbous`, `last_quarter`, `waning_crescent` 순으로 순환한다.
