# 날씨 이벤트

[🇺🇸 English](weather.md) / [🇰🇷 한국어](weather.ko-KR.md)

`weather`는 설정한 좌표의 현재 날씨를 Open-Meteo Forecast API(`current=weather_code`)로 조회해 WMO 날씨 코드를 아바타 키로 매핑한다.

## 설정

```toml
[event.weather]
lat = 37.5665
lon = 126.9780
allowed = ["rain", "snow"]
```

- `lat`, `lon`: 필수 위도(`-90`부터 `90`)와 경도(`-180`부터 `180`).
- `allowed`: `clear`, `cloudy`, `rain`, `snow` 중 허용할 날씨 키 목록. 생략하면 네 가지 날씨를 모두 허용한다.

## WMO 코드 매핑

| 아바타 키 | WMO 날씨 코드 |
| --- | --- |
| `clear` | `0`, `1` |
| `cloudy` | `2`, `3`, `45`, `48` |
| `rain` | `51`, `53`, `55`, `56`, `57`, `61`, `63`, `65`, `66`, `67`, `80`, `81`, `82`, `95`, `96`, `97`, `99` |
| `snow` | `71`, `73`, `75`, `77`, `85`, `86` |
