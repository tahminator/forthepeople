# spot — MCP server plan

spot runs the shared MCP server at `/mcp` with the shared OAuth 2.1 authorization server, consent page and Settings → MCP.

## 1. Scopes

| Scope | Resource | Grants |
| ----- | -------- | ------ |
| `spot:read` | `<PUBLIC_URL>/mcp` | `get_now_playing` |
| `spot:control` | `<PUBLIC_URL>/mcp` | every other tool |

`spot:control` is optional on the consent page and allowed by default. Without it the other tools aren't listed. An app connected before the scope existed keeps only `spot:read` until the person connects it again.

## 2. `get_now_playing`

No arguments. Returns the song, artists, album, uri, link, progress, length, volume, shuffle, repeat and device for whatever the person is playing on any device, or that nothing is playing. Read-only and idempotent.

## 3. Control tools

| Tool | Input | Does |
| ---- | ----- | ---- |
| `search_music` | `query`, `kinds` (`track` by default) | Up to 10 matches of each kind from Spotify's catalog |
| `list_devices` | | The devices Spotify can play on now |
| `play` | `uris` | Up to 100 songs, or one album, artist or playlist; without `uris` it resumes |
| `pause` | | |
| `skip` | `direction` (`next`, `previous`) | |
| `seek` | `positionMs` | |
| `set_volume` | `volumePercent` (0 to 100) | |
| `set_shuffle` | `enabled` | |
| `set_repeat` | `mode` (`off`, `context`, `track`) | |
| `add_to_queue` | `uri` of a song | |
| `transfer_playback` | `deviceId` | Moves the music and keeps it playing or paused |

- Every command except `transfer_playback` takes an optional `deviceId` and otherwise goes to the active device. The server never picks a device: with none active it says to call `list_devices`.
- `play` and `add_to_queue` take Spotify URIs or `open.spotify.com` links, checked before anything is sent.
- A command returns only that Spotify accepted it. Spotify applies it a moment later, so reading the player straight away could return the old state.
- The server sends each command once and never retries it, because a skip or a queued song would happen twice.
- Spotify's refusals become messages the assistant can act on: no active device, Premium needed, unknown device or song, or a state that doesn't allow the command, such as pausing paused music.

Every tool fails with a message asking the person to connect Spotify when they haven't. Song, artist, playlist and device names are written by other people, and the server instructions tell assistants to treat them as data and to change playback only when the person asks.

## 4. Left out

Reading or changing the library: liked songs, the person's own playlists and follows. They would need their own scope and consent choice.
