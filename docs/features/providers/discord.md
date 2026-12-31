# Discord Bot Provider

[🇺🇸 English](discord.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](discord.ko-KR.md)

The `discord` target updates the bot's global avatar. It does not change a personal account, a server-specific profile, or the bot's banner.

## Bot token

1. Create or select an application in the [Discord Developer Portal](https://discord.com/developers/applications).
2. Open **Bot** and obtain the bot token. **Reset Token** invalidates the previous token, so update any other services that use it.
3. Set `DISCORD_BOT_TOKEN` to the token alone, without the `Bot ` prefix. Keep it out of `avash.toml`. For GitHub Actions, pass a repository secret through the [Discord bot input](../action/github-action.md#discord-bot).

## Usage

```sh
avash set avatar.png -t discord --dry-run
avash set avatar.png -t discord
avash run -t discord
```

Set `targets = ["discord"]` in [avash.toml](../config/toml.md) to select the bot by default. When you omit both `targets` and `-t`, a nonempty `DISCORD_BOT_TOKEN` enables automatic selection. A dry run checks local settings without authenticating with Discord.

## Synchronization

1. The provider preserves PNG, JPEG, and GIF data and converts WebP and AVIF to PNG.
2. It sends only the `avatar` field as a Base64 [image data URI](https://docs.discord.com/developers/reference#image-data) to [`PATCH /users/@me`](https://docs.discord.com/developers/resources/user#modify-current-user) using bot authentication. The returned avatar hash becomes `image_id`.
3. Each sync uploads the selected image, even if it has not changed. On a [rate limit](https://docs.discord.com/developers/topics/rate-limits), the command reports the wait time when Discord provides it and exits without retrying.
