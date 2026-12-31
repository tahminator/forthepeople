# spot — plan

spot is a Spotify client that runs as a PWA at `spot.tahmid.io` and as a Mac and Windows app, from one frontend.

## 1. Why it is built this way

- A playback test (the first version of this app) proved that Spotify's Web Playback SDK plays full songs in the Mac's system webview, through FairPlay. That is why the desktop app is a Wails window and not Electron with Widevine. On Windows the same window is WebView2, which has its own Widevine.
- The browser calls Spotify's Web API directly. It allows cross-origin calls, so a proxy would only add delay and load.
- The desktop app plays without a server. It signs in with PKCE through the browser and a loopback redirect. It asks spot.tahmid.io for the Client ID when someone signs in, remembers it, and keeps working if the server is down. People running their own copy can enter their own Client ID.

## 2. Spotify connection (hosted)

| Route | Does |
| ----- | ---- |
| `GET /spotify/start` | Sends a signed-in person to Spotify, with a one-time state in a cookie |
| `GET /spotify/callback` | Checks the state and hands over to `/spotify/finish` so the session cookie is sent |
| `GET /spotify/finish` | Exchanges the code, reads the profile, saves the encrypted refresh token, returns to `/`, or to `/connect?error=…` with `denied`, `failed`, `not_allowed` or `unavailable` |
| `GET /api/spotify` | The connected account, or `{}` |
| `POST /api/spotify/token` | A short-lived access token, or 404 when not connected |
| `DELETE /api/spotify` | Forgets the connection |

One connection per user, in `spotify_connections`. When Spotify says the refresh token is no longer valid, the row is deleted and the app shows the connect page again.

## 3. Desktop app

`cmd/desktop` serves the built frontend and answers `/api/me`, `/api/spotify`, `/api/spotify/token` and `/version` with the hosted shapes, plus `/api/desktop/sign-in` (`GET` status, `POST` to start, with a Client ID only when someone brings their own, `DELETE` to cancel). The callback listens on `127.0.0.1:43117` only while a sign-in is waiting. The refresh token is in the Keychain, or Credential Manager on Windows. Settings hides Account, Admin and MCP.

## 4. Spotify's five people

Spotify allows five people per Client ID while an app is in development mode. `spotify_people` has one row per Spotify account, so someone on both apps counts once.

- The web app adds a row when Spotify is connected. Disconnecting keeps it, because the person still holds a place in Spotify's dashboard.
- The desktop app calls `POST /api/spotify/mac-sign-ins` after signing in and each time it opens, unless it uses another Client ID. It sends a short-lived access token, which the server uses once to read the Spotify name and ID and does not store. The endpoint has no session, so it is limited to 60 calls an hour.
- Admin lists the people and can stop counting one. Every new person sends a push to admins who turned notifications on, which needs the `VAPID_*` variables.
- The count can differ from Spotify's own list, which has no API.

## 5. Player

`src/lib/player` keeps one snapshot: song, position, device, shuffle, repeat, volume. Commands show their result right away and are corrected by what Spotify reports next.

- Music plays on the active Spotify device if there is one, otherwise here.
- Local changes come from the SDK. Other devices are polled every 5 seconds while spot is visible, and every 30 seconds when nothing is playing.
- iOS starts audio only after a tap, so every play action activates the SDK's audio element first. iOS ignores the volume of this device, so on iPhone and iPad the volume of other devices is in the Play on menu. The player keeps the same layout for every device. Playing with the phone locked is up to iOS and is not guaranteed.
- The SDK reports positions to the system's now playing controls in milliseconds instead of seconds. spot loads the SDK's frame from its own `spotify-player.html`, which corrects them. If Spotify renames its frame, spot falls back to it unchanged.
- Home, playlists, Liked Songs, saved albums and followed artists are kept in IndexedDB and shown before Spotify answers.

- The player and Up next are sheets over the current page, not routes. They follow the finger (`src/lib/gestures`), and opening a page from them closes them.
- Swiping the mini player or the artwork skips. Swiping a song right adds it to the queue. Add to playlist drags away on phones.
- Spotify has no API to reorder the queue, so its rows don't drag.

## 6. Configuration

The shared variables, plus `SPOTIFY_CLIENT_ID` and `SPOTIFY_CLIENT_SECRET` (both required). `VAPID_*` is optional and turns on notifications. `PUBLIC_URL` can't use `localhost`, because Spotify refuses it as a redirect URI.

## 7. Limits from Spotify

Since February 2026 a new Spotify app needs a Premium owner, allows five users added by hand, returns at most 10 search results or artist albums a page, and has no artist top songs, new releases or editorial browsing. Some playlists, such as the ones Spotify makes, can be played but not listed.

## 8. Left out

Lyrics, podcasts and audiobooks, downloads, creating or reordering playlists, removing songs from a playlist, song notifications, menu bar controls and automatic updates for the desktop app.

## 9. Checking it by hand

On a phone, a Mac and Windows: connect, play a song from Home, a playlist and Search, let it run into the next song, seek, skip, shuffle, repeat, move playback to another device and back, like a song, add one to a playlist and the queue, lock the phone while playing, disconnect and connect again.
