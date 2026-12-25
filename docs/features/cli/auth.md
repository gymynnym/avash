# Auth Command

[🇺🇸 English](auth.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](auth.ko-KR.md)

`avash auth` runs a one-time WordPress.com OAuth2 authorization code flow to obtain a `GRAVATAR_ACCESS_TOKEN` for [`avash run`](run.md) and the [GitHub Action](../action/github-action.md).

## Required Environment Variables

| Variable | Description |
| --- | --- |
| `GRAVATAR_CLIENT_ID` | OAuth2 application client ID created at the [Gravatar Developer Dashboard](https://gravatar.com/developers/new-application). |
| `GRAVATAR_CLIENT_SECRET` | OAuth2 application client secret. |
| `GRAVATAR_REDIRECT_URI` | Redirect URL added in the created application's settings on the Gravatar Developer Dashboard (for example `http://127.0.0.1:8787/callback`). |

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-timeout` | `5m` | Maximum time to wait for a loopback OAuth2 callback. |

## Authorization Flow

1. Validates `GRAVATAR_CLIENT_ID`, `GRAVATAR_CLIENT_SECRET`, and `GRAVATAR_REDIRECT_URI`.
2. Generates a random CSRF `state` value and builds the authorization URL targeting `https://public-api.wordpress.com/oauth2/authorize` with indexed scopes `auth`, `gravatar-profile:read`, and `gravatar-profile:manage`.
3. If `GRAVATAR_REDIRECT_URI` uses a loopback host (`127.0.0.1`, `localhost`, or `::1`), starts a temporary local HTTP server to capture the `code` and verify `state` automatically. For non-loopback URIs, prints the URL and reads the authorization code from standard input.
4. Exchanges the authorization code at `https://public-api.wordpress.com/oauth2/token` and prints `GRAVATAR_ACCESS_TOKEN=<token>`.
