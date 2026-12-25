# 공휴일 이벤트

[🇺🇸 English](holiday.md) / [🇰🇷 한국어](holiday.ko-KR.md)

`holiday`는 Nager.Date Public Holidays API(`GET /api/v3/PublicHolidays/{year}/{countryCode}`)를 조회해 설정한 시간대의 오늘 날짜에 해당하는 공휴일을 매칭한다.

## 설정

```toml
[event.holiday]
country = "US"
allowed = ["christmas", "thanksgiving"]
timezone = "America/New_York"
```

- `country`: 필수 2자리 ISO 3166-1 alpha-2 국가 코드(예: `US`, `KR`, `JP`).
- `allowed`: 매칭할 공휴일 슬러그 목록. 공휴일 이름을 소문자 하이픈 슬러그로 정규화하고 끝의 `-day`를 제거한 형태도 함께 비교하므로 `"christmas"`가 `"Christmas Day"`와 일치하며 `<avatar-dir>/holiday/christmas.<ext>`를 탐색한다. 생략하면 오늘 공휴일 중 대응 아바타 이미지가 존재하는 항목을 사용한다.
- `timezone`: 선택적 IANA 시간대 개별 재정의 값.
