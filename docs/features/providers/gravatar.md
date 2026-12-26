# Gravatar Provider

[🇺🇸 English](gravatar.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](gravatar.ko-KR.md)

Target name: `gravatar`

Updates the active avatar for a Gravatar account email using the Gravatar REST API v3.

## Environment Variables

| Variable | Required | Description |
| --- | --- | --- |
| `GRAVATAR_ACCESS_TOKEN` | Yes | Gravatar OAuth2 Bearer token issued with [`avash auth`](../cli/auth.md). |
| `GRAVATAR_EMAIL` | Yes | Gravatar account email address (automatically trimmed, lowercased, and hashed with SHA-256). |

## Synchronization Behavior

1. Calls `GET /v3/me/avatars?selected_email_hash=<EMAIL_HASH>` to inspect existing avatars.
2. Matches avatars tagged with `avash:<event>/<key>:<sha256-prefix>` in `alt_text`:
   - If the matching avatar is already `selected`, skips modification and reports `unchanged`.
   - If the matching avatar exists but is inactive, activates it via `POST /v3/me/avatars/{imageId}/email`.
   - Otherwise uploads the image via `POST /v3/me/avatars?selected_email_hash=<EMAIL_HASH>&select_avatar=true` and writes the tag via `PATCH /v3/me/avatars/{imageId}`.
