# spot Style Guide

Follow the repository [STYLEGUIDE.md](../../STYLEGUIDE.md) for everything shared by the apps. This guide adds only spot's own rules, collected from the plans under [agents/plan](agents/plan). Paths are relative to `apps/spot` unless they start with `internal/` at the repository root, `packages/` or `tools/`.

## Go

- The server never proxies Spotify. It keeps the refresh token, hands out access tokens at `POST /api/spotify/token`, and calls Spotify itself only to finish a connection and to answer the MCP tools.
- Encrypt the refresh token with additional data tied to its user. Replace or delete a stored token only when it still equals the one that was read, so two requests refreshing at once can't undo each other.
- `tools/secretguard` allows `Reveal()` in spot only in `internal/service`, `internal/spotify`, `internal/handler`, and `cmd/desktop/internal/{keychain,server}`.
- `cmd/desktop` answers the same `/api/me` and `/api/spotify*` routes as the server, with the same shapes. Change both together.
- In the desktop app the refresh token lives only in the macOS Keychain or Windows Credential Manager. The Client ID and account name live in the settings file.

## Frontend

- Spotify responses are parsed with the zod schemas in `src/lib/spotify/models.ts`, and components only see those models.
- `src/lib/player` owns playback. Components read it with `usePlayerValue` or `usePlayer` and call `player`; they never touch the SDK or `/me/player` themselves. Prefer `usePlayerValue` with a narrow selector in lists, so a row renders only when its own state changes.
- Position is derived from the last known position and the clock. Never store a ticking position in the player.
- When the music plays here the SDK reports every change, so nothing polls. When it plays elsewhere spot asks Spotify every 5 seconds, and only while it is visible.
- Query keys come from `src/lib/queries/keys.ts` and start with `["get", "/spotify/…"]`, which is what refresh, disconnect and the offline cache match on.
- `isDesktopApp` (`VITE_DESKTOP`) is only for sign-in, settings, terms and the desktop download link. Everything else is the same in both.
- Skeletons match the size of the rows they stand in for (`RowsSkeleton`, `ShelfSkeleton`, `CollectionHeaderSkeleton`), so nothing moves when music loads. The screen shown while spot opens (`LoadingScreen`) is Home itself with these skeletons: change it together with Home.
