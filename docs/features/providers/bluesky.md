# Bluesky Provider

[🇺🇸 English](bluesky.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](bluesky.ko-KR.md)

Target name: `bluesky`

Updates the profile avatar (`app.bsky.actor.profile`) for a Bluesky or custom AT Protocol PDS account using an App Password.

## Issuing an App Password

1. Open [Bluesky App Passwords](https://bsky.app/settings/app-passwords) (**Settings** > **Privacy and Security** > **App Passwords**).
2. Select **Add App Password**, enter a name such as `avash` (leave direct messages unchecked), and copy the generated password.

![Bluesky Add App Password](../../screenshots/bluesky-app-password.png)

## Environment Variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `BLUESKY_IDENTIFIER` | Yes | | Bluesky handle (for example `alice.bsky.social`) or DID. |
| `BLUESKY_APP_PASSWORD` | Yes | | App Password generated in Bluesky Settings. |
| `BLUESKY_SERVICE_URL` | No | `https://bsky.social` | Optional AT Protocol PDS or entryway base URL for self-hosted accounts. |

## Synchronization Behavior

1. Ensures the avatar satisfies the `app.bsky.actor.profile` schema (`image/png` or `image/jpeg`, up to 1,000,000 bytes). Non-PNG/JPEG inputs (`.webp`, `.avif`, `.gif`) or oversized files are automatically converted or compressed within the limit.
2. Authenticates via `com.atproto.server.createSession` and resolves the account's `#atproto_pds` `serviceEndpoint` from `didDoc` when available.
3. Fetches the existing `app.bsky.actor.profile` (`self`) record via `com.atproto.repo.getRecord` and compares `avatar.ref.$link` against the deterministic raw CIDv1 (`bafkrei...`) of the prepared image bytes:
   - If the CID matches, skips uploading and reports `unchanged`.
   - Otherwise uploads the image with `com.atproto.repo.uploadBlob` and updates `app.bsky.actor.profile` with `com.atproto.repo.putRecord`, preserving all existing profile fields (`displayName`, `description`, `banner`, and other attributes).
