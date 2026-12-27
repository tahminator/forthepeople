# sklcreds Style Guide

Follow the repository [STYLEGUIDE.md](../../STYLEGUIDE.md) for everything shared by the apps: general rules, Go structure, API, persistence, security, quality and tests, the frontend stack, data and components, the shared design language, database changes and CI/CD. This guide adds only sklcreds' own rules, collected from the plans under [agents/plan](agents/plan) ([init.md](agents/plan/init.md) for the base app, [credentials.md](agents/plan/credentials.md) for the credential set, [mcp.md](agents/plan/mcp.md) for the MCP tool). Paths are relative to `apps/sklcreds` unless they start with `internal/` at the repository root, `packages/` or `tools/`.

## Go backend

- A user has at most one credential set, keyed by `user_id`, and every save replaces all of it. Never add a partial update: the MCP tool and Test rely on a saved set always having an email, a password and an authenticator key.
- Authenticator parsing and code generation live in `internal/totp` and use only the standard library (`crypto/hmac`, `crypto/sha1`, `crypto/sha256`, `crypto/sha512`, `encoding/base32`). It takes the key as bytes and the instant as an argument; nothing in it reads the clock. Services take `now func() time.Time`.
- Input errors wrap `errs.ErrInvalid` with a message written for the person typing, because the form shows it as is.
- The Test endpoint and `get_credentials` both call `CredentialService.Login`, so they always return the same thing. Change one only by changing the service.

## Security and operations

- Encrypt the password and the normalized authenticator key with the additional data `credentials/<user ID>/password` and `credentials/<user ID>/totp_secret`. Changing `SECRET_KEY` makes every saved login unreadable.
- Carry the password and key as `secret.String`. `tools/secretguard` allows `Reveal()` in sklcreds only in `internal/service` (to seal and to parse the key), `internal/handler` (the Test response) and `internal/mcpserver` (the tool output). Read DTOs never include the password, the key or ciphertext.
- depguard (`sklcreds-*` rules in the root `.golangci.yml`): `internal/handler` and `internal/server` never import `internal/encryption`, `internal/pgkit`, pgx or `internal/repository/postgres` (their tests may); repositories and domain never import encryption; `internal/totp` never imports encryption, repository or service; `internal/mcpserver` never imports service, totp, encryption, session, oauthserver, pushsub, httpkit, pgkit or pgx.
- gosec's weak-hash findings are excluded only for `internal/totp/totp.go`, because RFC 6238 defines HMAC-SHA1 as the default and most school authenticators use it.
- sklcreds never sends push notifications. The shared push routes stay registered with `push.Disabled{}` because `@forthepeople/platform` types them against every app ([init.md](agents/plan/init.md) §4).

## Frontend

- The password is never shown unless the person taps it in the Test result, and it is never written to local storage, the query cache or logs. The Test result lives only in the mutation that fetched it.
- Form fields for the login turn off autocomplete, autocorrect and capitalization so the browser doesn't offer the person's own saved passwords or change the key.
- sklcreds has no server paths of its own (`src/server-paths.ts`), no tab bar and no app tokens in `src/index.css`.
