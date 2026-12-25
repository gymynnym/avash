# Holiday Event

[🇺🇸 English](holiday.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](holiday.ko-KR.md)

`holiday` queries the Nager.Date Public Holidays API (`GET /api/v3/PublicHolidays/{year}/{countryCode}`) and matches holidays falling on today's date in the configured timezone.

## Configuration

```toml
[event.holiday]
country = "US"
allowed = ["christmas", "thanksgiving"]
timezone = "America/New_York"
```

- `country`: required two-letter ISO 3166-1 alpha-2 country code (for example `US`, `KR`, `JP`).
- `allowed`: optional list of holiday slugs to match. Holiday names are normalized into lowercase hyphenated slugs (and a trailing `-day` suffix is also matched), so `"christmas"` matches `"Christmas Day"` and resolves `<avatar-dir>/holiday/christmas.<ext>`. When omitted, any holiday today matches if a corresponding avatar image exists.
- `timezone`: optional IANA timezone override.
