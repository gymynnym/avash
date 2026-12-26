# Bluesky Provider

[🇺🇸 English](bluesky.md) / [🇰🇷 한국어](bluesky.ko-KR.md)

대상 이름: `bluesky`

App Password를 사용해 Bluesky 또는 자체 호스팅 AT Protocol PDS 계정의 프로필 아바타(`app.bsky.actor.profile`)를 동기화한다.

## App Password 발급

1. [Bluesky App Passwords](https://bsky.app/settings/app-passwords)(**Settings** > **Privacy and Security** > **App Passwords**)로 이동한다.
2. **Add App Password**를 선택해 `avash` 같은 이름을 입력하고(Direct Messages 권한은 체크하지 않음) 생성된 비밀번호를 복사한다.

![Bluesky App Password 추가 화면](../../screenshots/bluesky-app-password.png)

## 환경변수

| 환경변수 | 필수 여부 | 기본값 | 설명 |
| --- | --- | --- | --- |
| `BLUESKY_IDENTIFIER` | 예 | | Bluesky 핸들(예: `alice.bsky.social`) 또는 DID. |
| `BLUESKY_APP_PASSWORD` | 예 | | Bluesky 설정에서 발급한 App Password. |
| `BLUESKY_SERVICE_URL` | 아니요 | `https://bsky.social` | 자체 호스팅 PDS 사용 시 지정하는 AT Protocol 서비스 URL. |

## 동기화 동작

1. 아바타 이미지가 `app.bsky.actor.profile` 스키마(`image/png` 또는 `image/jpeg`, 최대 1,000,000바이트)를 충족하도록 준비한다. `.webp`, `.avif`, `.gif` 형식이거나 1 MB를 초과하는 이미지는 자동으로 PNG/JPEG 변환 및 압축을 수행한다.
2. `com.atproto.server.createSession`으로 세션을 생성하고, 응답 `didDoc`에 `#atproto_pds` `serviceEndpoint`가 포함되어 있으면 해당 PDS 주소를 사용한다.
3. `com.atproto.repo.getRecord`로 현재 `app.bsky.actor.profile`(`self`) 레코드를 조회하고, 준비한 이미지 바이트의 raw CIDv1(`bafkrei...`)과 현재 `avatar.ref.$link`를 비교한다.
   - CID가 일치하면 업로드와 레코드 쓰기를 건너뛰고 `unchanged`를 출력한다.
   - 일치하지 않으면 `com.atproto.repo.uploadBlob`으로 이미지를 업로드한 뒤 기존 프로필 필드(`displayName`, `description`, `banner` 등)를 유지한 채 `com.atproto.repo.putRecord`로 아바타만 갱신한다.
