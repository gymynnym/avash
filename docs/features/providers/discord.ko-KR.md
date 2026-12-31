# Discord Bot Provider

[🇺🇸 English](discord.md) / [🇰🇷 한국어](discord.ko-KR.md)

`discord` 대상은 봇의 전역 아바타를 변경한다. 개인 계정, 서버별 프로필, 봇 배너는 변경하지 않는다.

## 봇 토큰

1. [Discord Developer Portal](https://discord.com/developers/applications)에서 앱을 생성하거나 기존 앱을 선택한다.
2. **Bot** 메뉴에서 봇 토큰을 발급받는다. **Reset Token**을 누르면 이전 토큰이 무효화되므로 같은 토큰을 사용하는 다른 서비스의 설정도 갱신한다.
3. `DISCORD_BOT_TOKEN` 환경변수에 `Bot ` 접두어 없이 토큰만 지정한다. 토큰은 `avash.toml`에 기록하지 않는다. GitHub Actions에서는 저장소 시크릿을 [Discord 봇 입력값](../action/github-action.ko-KR.md#discord-봇)으로 전달한다.

## 사용 예시

```sh
avash set avatar.png -t discord --dry-run
avash set avatar.png -t discord
avash run -t discord
```

[avash.toml](../config/toml.ko-KR.md)에 `targets = ["discord"]`를 지정하면 봇을 기본 대상으로 선택한다. `targets`와 `-t`를 모두 생략하면 `DISCORD_BOT_TOKEN` 값이 있을 때 봇을 자동으로 선택한다. `--dry-run`은 Discord 인증 요청 없이 로컬 설정을 검사한다.

## 동기화 동작

1. PNG, JPEG, GIF 이미지는 원본을 유지하고 WebP와 AVIF 이미지는 PNG로 변환한다.
2. 봇 토큰으로 인증하고 [`PATCH /users/@me`](https://docs.discord.com/developers/resources/user#modify-current-user)에 `avatar` 필드만 Base64 [이미지 데이터 URI](https://docs.discord.com/developers/reference#image-data)로 전송한다. 응답의 아바타 해시를 `image_id`로 출력한다.
3. 이미지가 같아도 동기화할 때마다 업로드한다. [요청 제한](https://docs.discord.com/developers/topics/rate-limits)에 도달하면 Discord가 제공한 대기 시간이 있을 때 이를 출력하고 재시도 없이 종료한다.
