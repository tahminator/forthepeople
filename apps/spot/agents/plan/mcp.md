# spot — MCP server plan

spot runs the shared MCP server at `/mcp` with the shared OAuth 2.1 authorization server, consent page and Settings → MCP, and one read tool.

## 1. Scope

| Scope | Resource | Grants |
| ----- | -------- | ------ |
| `spot:read` | `<PUBLIC_URL>/mcp` | `get_now_playing` |

## 2. `get_now_playing`

No arguments. Returns the song, artists, album, link, progress, length and device for whatever the person is playing on any device, or that nothing is playing. It fails with a message asking the person to connect Spotify when they haven't. Read-only and idempotent. Song, artist and device names are written by other people, and the server instructions tell assistants to treat them as data.

## 3. Left out

Tools that play, pause, search or change the library. They would need a second scope and a consent choice, so they get their own plan.
