# Priority and Concurrent Fetching

[🇺🇸 English](priority.md) / [🇰🇷 &#xD55C;&#xAD6D;&#xC5B4;](priority.ko-KR.md)

The event engine builds only the enabled events listed in `event.priority` (configured in [TOML Configuration](../config/toml.md)).

## Concurrent Fetching

Before evaluating conditions, the engine runs every enabled event that requires external API data ([`weather`](weather.md), [`holiday`](holiday.md)) concurrently in separate goroutines. If any fetch fails, all errors are joined and returned before Gravatar is touched.

## Priority Resolution

After external inputs succeed, the engine iterates through `event.priority` in order. An event matches only when both of the following hold:

1. Its condition matches the current time or external state and passes its `allowed` filter.
2. A corresponding image file exists in the [avatar directory](../config/avatars.md).

The first matching event wins and terminates the search. If an event matches conceptually but lacks a local avatar file, evaluation continues to the next event in `event.priority`.
