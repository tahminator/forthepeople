# sklcreds — MCP server plan

sklcreds keeps cal's MCP server at `/mcp` and its OAuth 2.1 authorization server (PKCE, client ID metadata documents and dynamic registration, the consent page, Settings → Apps), with one read tool that hands an assistant the person's school login. Depends on [credentials.md](credentials.md).

## 1. What is kept from cal

`internal/oauth`, `internal/oauthserver` and `internal/mcpkit` (shared), the four OAuth tables, the OAuth metrics and rate-limit scopes, `internal/mcpserver` (`server.go`, `registry.go`, `definitions.go`, `openapi.go`, `interfaces.go`, the per-grant call limit), the consent page, Settings → Apps with the endpoint and connected apps, and the `MCP_*` variables. The `sklcreds-mcpserver` depguard rule keeps `internal/mcpserver` away from `internal/service`, `internal/totp`, `internal/encryption`, `session`, `oauthserver`, `pushsub`, `httpkit`, `pgkit` and pgx. It declares `CredentialReader`, which `CredentialService` satisfies as is, so there is no adapter file.

## 2. Scope and resource

| Scope | Resource | Grants |
| ----- | -------- | ------ |
| `sklcreds:read` | `<PUBLIC_URL>/mcp` | `get_credentials` |

It is the only scope, so every grant has it and there are no optional scopes on the consent page. Tokens for `/mcp` are refused anywhere else.

## 3. `get_credentials`

No arguments. Returns exactly:

```json
{ "email": "ada@school.edu", "password": "hunter2", "totp": { "code": "287082", "remainingMs": 21000 } }
```

- `email`: the saved school email.
- `password`: the saved password, in plain text.
- `totp.code`: the current authenticator code, 6 or 8 digits.
- `totp.remainingMs`: milliseconds until that code expires, between 1 and the period.

Every field is always present, because a set can only be saved complete ([credentials.md](credentials.md) §1). With nothing saved the call fails with "no school login is saved in sklcreds yet; ask the person to save one in the app first".

It calls `CredentialService.Login`, the same method as the main page's Test button, with a 15-second timeout. Annotations: read-only, idempotent, not destructive, closed-world. Calls count against the shared per-grant limit (120 a minute) and are recorded as `sklcreds_mcp_tool_calls_total{tool="get_credentials"}`.

## 4. Server instructions and tool description

The server instructions say that sklcreds holds one person's school login; that the email, password and code are theirs, to be used only to sign in to their school's own sites when they ask; never to repeat the password back in chat, write it anywhere else or send it to another site; and that when `remainingMs` is short the assistant should wait for it to pass and call again for a fresh code rather than submit one about to expire.

## 5. Consent and Settings → Apps

- Read title: "See your school email, password and current authenticator code".
- Limits: "It can only read your saved login. It cannot change or delete it."
- Data notice: "Your school password and authenticator codes will be sent to this app and the AI model it uses. Only connect assistants you trust to sign in as you."
- Settings → Apps summarizes every grant as "Read only" and describes the endpoint as reading "your school login".

## 6. Risks

Whoever holds a token can sign in as the person at school. Mitigations are the short-lived tokens and grant expiry in [init.md](init.md) §11, revoking from Settings → Apps, deleting the login from the main page (the next call fails), and the instructions above. There is no write tool, so a token can never change or remove the saved login.
