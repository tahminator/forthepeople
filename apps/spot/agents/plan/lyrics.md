# spot — lyrics

The microphone button in the player opens Lyrics, a sheet over the player like Up next.

## Where they come from

Spotify's API has no lyrics, so spot asks [LRCLIB](https://lrclib.net/docs), a free database that people add to. It needs no key or account and allows cross-origin calls, so the page asks it directly, the same way it asks Spotify.

- spot asks only when Lyrics is open, for the song that is playing. LRCLIB gets the title, first artist and length, and sees the device's IP address. Nothing about the account is sent. The terms text says so.
- First `GET /api/get`, with the length but without the album, because an album name LRCLIB doesn't know finds nothing. It already understands titles such as "Song - Remastered 2011".
- If that has no timed lyrics, `GET /api/search` with the title cut down to the song's name. Only results within 3 seconds of the song's length count, and timed ones win.
- Answers stay in memory for an hour and are not kept in IndexedDB.

## What it shows

| LRCLIB has | Lyrics shows |
| ---------- | ------------ |
| Timed lyrics | Every line, with the current one highlighted and kept in view. Tapping a line plays from there |
| Plain lyrics | The text, without following the song |
| An instrumental | "Instrumental" |
| Nothing | "No lyrics" |

- The current line comes from the player's position and the clock, so it also works for music on another device. There it can be off by as much as Spotify's reported position is.
- Scrolling by hand stops the following for 4 seconds, and the next line after that brings it back.
- The top of every sheet drags it closed, even when the sheet is scrolled down.

## Left out

Word-by-word highlighting, translations, fixing or adding lyrics, choosing between versions, and lyrics offline.
