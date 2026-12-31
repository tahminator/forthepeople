# spot — plan

spot is a Spotify client that runs as a PWA at `spot.tahmid.io` and as a Mac and Windows app, from one frontend.

## 1. Why it is built this way

- A playback test (the first version of this app) proved that Spotify's Web Playback SDK plays full songs in the Mac's system webview, through FairPlay. That is why the desktop app is a Wails window and not Electron with Widevine. On Windows the same window is WebView2, which has its own Widevine.
- The browser calls Spotify's Web API directly. It allows cross-origin calls, so a proxy would only add delay and load.
- The desktop app needs the same Google sign-in as the web app and gets its Spotify tokens from the server, so only people on the allow-list can use it. The cost is that it stops when the server is down for longer than a Spotify token lasts, about an hour.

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

`cmd/desktop` serves the built frontend and forwards every other `/api/` request to the server with its own spot session, which never reaches the page. The session is in the Keychain, or Credential Manager on Windows. A 401 from the server deletes it. Settings hides MCP and Notifications.

Signing in: `POST /api/desktop/sign-in` listens on a free `127.0.0.1` port and opens `/auth/google/login?desktop_port=&desktop_challenge=&desktop_state=` in the browser. After Google, the server checks the allow-list and redirects to that port with a sealed code that lasts two minutes. The app swaps the code and its PKCE verifier for a session at `POST /api/auth/desktop-session`. `POST /api/desktop/connect-spotify` opens `/spotify/start` in the same browser, which is signed in by then.

Installing: on a Mac or 64-bit Windows, the web app's sign-in page and Settings link to `releases/latest`, which has both downloads and the steps for opening them the first time. Phones, tablets, Linux and the desktop app itself don't show the link. The Mac app needs Apple silicon. Chromium browsers say when a Mac has an Intel processor and the link hides, but Safari and Firefox can't tell, so Settings names Apple silicon next to it.

Updating: **Check for updates** in Settings asks for `spot-update.json`, which every release carries, and offers the version it names if that is newer. [Wails' updater](https://v3.wails.io/guides/updater) downloads the zip, checks its signature against the public key built into the app, swaps the app and restarts it. The routes are `GET /api/desktop/update` and `POST /api/desktop/update/check` and `/install`.

- The updater and that link read `releases/latest`, which covers the whole repository. If another app ever gets GitHub releases, create them with `--latest=false`.
- The updater replaces one file on Windows, so the web files are inside `spot.exe` (and inside the Mac binary, to keep one way).
- An app can only trust one key. After changing `SPOT_UPDATE_KEY`, everyone has to download the next version by hand.
- A build without a public key, like the ones from `just spot desktop`, hides the button.

**Launch at startup** in Settings is off until someone turns it on (`GET`, `POST` and `DELETE /api/desktop/startup`). The system keeps the choice, not spot, so the switch also follows what people change in Task Manager or System Settings.

- On Windows it is the `spot` value in the user's `Run` registry key, which holds the path of `spot.exe`. Updates keep that path. After someone moves `spot.exe`, opening it once points the value to the new place.
- On a Mac it is a login item (`SMAppService`).

Both apps check `/api/me` every minute. Removing someone in Admin deletes their sessions, so the next check signs them out and stops the player.

On a Mac the window has no title bar of its own. The app's background runs to the top and `--safe-area-top` keeps the first 32px free, the same way it keeps clear of the notch on a phone. The window buttons sit there and the strip drags the window, so nothing clickable may go in it. On Windows the title bar takes the app's background color and leaves out the icon. The window itself keeps its icon, because Windows shows it in the taskbar preview.

Hovering over spot in the Windows taskbar shows previous, play/pause and next under the preview (`cmd/desktop/internal/taskbar`). The page tells the app what is playing with `PUT /api/desktop/playback`, and a press comes back to it as a `spot:taskbar` event, so the buttons also control other devices. They are off when there is nothing to play.

## 4. Spotify's five people

Spotify allows five people per Client ID while an app is in development mode. `spotify_people` has one row per Spotify account, so someone on both apps counts once.

- The web app adds a row when Spotify is connected. Disconnecting keeps it, because the person still holds a place in Spotify's dashboard.
- The desktop app sends `X-Spot-App: desktop` with its requests, and asking for a Spotify token with it marks the person as using that app.
- Admin lists the people and can stop counting one. Every new person sends a push to admins who turned notifications on, which needs the `VAPID_*` variables.
- The count can differ from Spotify's own list, which has no API.

## 5. Player

`src/lib/player` keeps one snapshot: song, position, device, shuffle, repeat, volume. Commands show their result right away and are corrected by what Spotify reports next.

- Music plays on the active Spotify device if there is one, otherwise here.
- In Spotify's device lists the desktop app is "spot on" and the computer's hostname, which the page asks for at `GET /api/desktop/device`. A browser can't read the hostname, so the web app names the kind of device, such as "spot on iPhone".
- Local changes come from the SDK. Other devices are polled every 5 seconds while spot is visible, and every 30 seconds when nothing is playing.
- iOS starts audio only after a tap, so every play action activates the SDK's audio element first. iOS ignores the volume of this device, so on iPhone and iPad the volume of other devices is in the Play on menu. The player keeps the same layout for every device. Playing with the phone locked is up to iOS and is not guaranteed.
- The SDK reports positions to the system's now playing controls in milliseconds instead of seconds. spot loads the SDK's frame from its own `spotify-player.html`, which corrects them. If Spotify renames its frame, spot falls back to it unchanged.
- Opening spot asks for the account, the Spotify status and a Spotify token at the same time, and waits up to half a second for IndexedDB so saved music shows before anything is asked again.
- Opening a playlist asks for its songs and its details together. The header shows right away when a list already has it.
- Long song lists only keep the rows near the screen in the page (`use-visible-rows.ts`). Rendering all of a 1,000-song playlist made scrolling and going back slow.
- An artist page counts the songs by them you liked and opens them as a list. Spotify has no request for that, so spot reads the whole of Liked Songs once, four pages at a time, keeps it in IndexedDB and afterwards asks only for the first page to pick up changes.
- Liked Songs is laid out like a playlist, with a heart as its cover, and has Play and Shuffle. Spotify has no documented way to play Liked Songs as a whole, so spot sends up to 200 songs at a time: the newest ones, or a random pick from all of them. Shuffle waits until every liked song is known, which takes a moment only the first time.
- Recently played on Home follows where each of the last 50 songs in Spotify's history was played from: an album, a playlist, Liked Songs, or nothing, which means the song was played on its own. A song on its own shows as that song and plays when tapped, at most 6 of them so a list of search results can't fill the row. Playlists that aren't in the library are looked up once an hour. When Spotify won't show one, or the songs came from somewhere else such as an artist page, their album shows instead.
- spot starts Liked Songs as a list of songs, which Spotify's history doesn't trace back, so each device remembers the last 20 things started in spot and which songs came from Liked Songs (`play-log.ts`). Disconnecting or signing out forgets them.
- Search shows one page: a top result, songs, your own liked songs, artists, albums and playlists, with yours first. One request fetches them all, and See all opens the full list of one kind.
- Library searches your playlists by name and owner and filters them by you, by others or collaborative. Spotify has no request for either, so spot filters what it has and keeps loading pages while there is room to show more. Opening a playlist and going back keeps the search and filter.
- Playlists, albums, Liked Songs and an artist's liked songs have a search field and a sort button (`ListSearch`). Spotify can't search or sort inside a list, so the first use loads the whole list, four pages at a time. A search only finds a song: playing it carries on through the whole list. A sort is also the order Play and the songs after a tapped one follow, sent as up to 200 songs. Shuffle ignores both.
- Searching on an artist page asks Spotify for songs with the `artist:` filter, puts the liked ones first, and filters all of the artist's albums by name.
- The search and sort belong to one visit of a page (`use-list-filter.ts`), so going back keeps them and opening the page again starts clean. Tapping the field scrolls it to the top, clear of the keyboard.
- Home, playlists, Liked Songs, saved albums and followed artists are kept in IndexedDB and shown before Spotify answers.

- The player and Up next are sheets over the current page, not routes. They follow the finger (`src/lib/gestures`), and opening a page from them closes them.
- Swiping the mini player or the artwork skips. Swiping a song right adds it to the queue. Add to playlist drags away on phones.
- Lyrics is a third sheet, described in [lyrics.md](lyrics.md).
- Spotify has no API to reorder the queue, so its rows don't drag.

## 6. Configuration

The shared variables, plus `SPOTIFY_CLIENT_ID` and `SPOTIFY_CLIENT_SECRET` (both required). `VAPID_*` is optional and turns on notifications. `PUBLIC_URL` can't use `localhost`, because Spotify refuses it as a redirect URI.

## 7. Limits from Spotify

Since February 2026 a new Spotify app needs a Premium owner, allows five users added by hand, returns at most 10 search results or artist albums a page, and has no artist top songs, new releases or editorial browsing. Some playlists, such as the ones Spotify makes, can be played but not listed.

## 8. Left out

Podcasts and audiobooks, downloads, creating or reordering playlists, removing songs from a playlist, song notifications, menu bar controls, and looking for desktop updates without being asked.

## 9. Checking it by hand

On a phone, a Mac and Windows: connect, play a song from Home, a playlist and Search, let it run into the next song, seek, skip, shuffle, repeat, move playback to another device and back, like a song, add one to a playlist and the queue, lock the phone while playing, disconnect and connect again.
