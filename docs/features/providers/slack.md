# Slack Provider

[🇺🇸 English](slack.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](slack.ko-KR.md)

Target name: `slack`

Updates the profile photo for a Slack workspace account via the Slack Web API (`users.setPhoto`) using a User OAuth Token.

## Issuing a User OAuth Token

1. Create an app at [Slack API Apps](https://api.slack.com/apps) for the target workspace and add `users.profile:write` under **User Token Scopes** (not Bot Token Scopes).
2. Install the app to your workspace (**Create and Install** or **Install to Workspace**) and copy the **User OAuth Token** (`xoxp-...`) from **OAuth & Permissions**.

![Slack App Permissions Review](../../screenshots/slack-app-permissions.png)

## Environment Variables

| Variable | Required | Description |
| --- | --- | --- |
| `SLACK_USER_TOKEN` | Yes | Slack User OAuth Token (`xoxp-...`) granted the `users.profile:write` scope. Bot tokens (`xoxb-...`) are rejected because Slack restricts `users.setPhoto` to user tokens. |

## Synchronization Behavior

1. Ensures the avatar uses a Slack-supported image format (`image/png`, `image/jpeg`, or `image/gif`). Other supported local formats (`.webp`, `.avif`) are automatically decoded and encoded as PNG before upload.
2. Uploads the image as `multipart/form-data` (`image`) to `POST https://slack.com/api/users.setPhoto` with `Authorization: Bearer <SLACK_USER_TOKEN>` and reports the returned `avatar_hash` as `image_id`.
3. Because Slack re-encodes every uploaded photo and assigns a new `avatar_hash` on each upload without storing custom metadata, each synchronization uploads the selected image directly.
