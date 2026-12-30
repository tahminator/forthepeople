# spot

A small macOS app that answers one question: can Spotify's [Web Playback SDK](https://developer.spotify.com/documentation/web-playback-sdk) play a full song inside a [Wails](https://wails.io) window? It signs in, plays one song and shows which step failed, if any.

It is a test, not a deployed app. It has no database, image, release tags or production deployment, so it isn't in the app lists that CI/CD and `just gen` use. If playback works, the real app follows the [new-app skill](../../.agents/skills/new-app/SKILL.md).

## Run it

You need a Mac with Go, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just) and Xcode's command line tools (`xcode-select --install`), and Spotify Premium.

1. Create an app in [Spotify's developer dashboard](https://developer.spotify.com/dashboard) with the Web API and Web Playback SDK, and the redirect URI `http://127.0.0.1:43117/callback`.
2. From the repository root:

   ```sh
   pnpm install
   just spot run
   ```

3. Paste the app's Client ID, sign in in your browser, go back to spot and press **Play song**.
4. Listen for sound, let the song run past 30 seconds, then press **Copy results**.

## How it works

- Go serves the page and a small JSON API to the window. There is no open port except while you sign in, when `127.0.0.1` waits for Spotify's reply.
- Sign-in uses PKCE, so there is no client secret. The Client ID is saved in `~/Library/Application Support/spot/settings.json`. Tokens stay in memory, so you sign in again each time you open spot.
- The page loads Spotify's SDK, which uses the webview's FairPlay to decrypt audio.
- "Copy protection" can read "Not visible here" and playback still work: Spotify's player runs in its own secure frame, which can see more than this page.

`just spot check-mac` typechecks the macOS code on any computer. `just spot build` only builds `apps/spot/bin/spot.app`.
