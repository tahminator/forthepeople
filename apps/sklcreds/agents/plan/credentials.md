# sklcreds — Credentials plan

Each user keeps one credential set: their school email, their school password and the authenticator (TOTP) key behind their school's two-step sign-in. This plan owns how the set is stored, how authenticator codes are made, the API endpoints and the main page. [mcp.md](mcp.md) hands the same set to an assistant. Builds on [init.md](init.md).

## 1. Rules

- One set per user. Saving replaces the whole set.
- All three fields are required on every save, so a saved set is always complete: `get_credentials` and Test always return an email, a password and a code, and there is no state where only some of them exist. Changing only the email means entering the password and key again; the form says so.
- The password and the authenticator key are write-only. No endpoint returns the key, and only Test and `get_credentials` return the password.
- sklcreds never contacts the school. It cannot tell a wrong password from a right one; Test shows what is saved, not whether it works.

## 2. Table

`000009_create_credentials`:

| Column | Type | Notes |
| ------ | ---- | ----- |
| `user_id` | `uuid` | Primary key, `REFERENCES users (id) ON DELETE CASCADE`: one set per user, removed with the user |
| `email` | `text` | As entered, trimmed |
| `password_ciphertext` | `text` | Base64 AES-256-GCM ciphertext |
| `totp_secret_ciphertext` | `text` | Base64 ciphertext of the key, normalized to unpadded upper-case base32 |
| `totp_algorithm` | `text` | `SHA1`, `SHA256` or `SHA512`, no `CHECK` |
| `totp_digits` | `integer` | `6` or `8` |
| `totp_period_seconds` | `integer` | `1` to `300` |
| `created_at`, `updated_at` | `timestamptz` | `updated_at` is set on every save |

The repository (`CredentialRepository`: `Find`, `Upsert`, `Delete`) filters every query on `user_id`. `Upsert` is one `INSERT ... ON CONFLICT (user_id) DO UPDATE`, so there is no transaction. `Find` turns no row into `errs.ErrNotFound`.

## 3. Encryption

`CredentialService` seals the password and the normalized key with the shared `internal/encryption` cipher and `SECRET_KEY`, through the same `Sealer` interface as the other apps (`EncryptBound`, `DecryptBound`). The additional data binds each value to its user and column, so a ciphertext copied to another row or column does not open:

- password: `credentials/<user ID>/password`
- authenticator key: `credentials/<user ID>/totp_secret`

Both travel as `secret.String` from the request body to the service and back out of `Login`. `Reveal()` is called only in `internal/service` (to seal, to parse the key), `internal/handler` (the Test response) and `internal/mcpserver` (the tool output), the three packages `tools/secretguard` allows for sklcreds. Nothing logs them. `*Ciphertext` fields stay in `domain`, `repository` and `service`.

## 4. Authenticator

### 4.1 Parsing

`totp.Parse` accepts either form and returns the key bytes and settings. Anything else is refused at save time with `errs.ErrInvalid` (`422`) and a message the form shows as is.

**Base32 key**, as shown under "can't scan the code": case-insensitive; spaces, tabs and dashes are ignored; trailing `=` padding is optional. It must decode as base32 (`A`–`Z`, `2`–`7`) to at least 10 bytes (16 characters, the shortest key common authenticator apps accept). Settings are the defaults: SHA1, 6 digits, 30 seconds.

**`otpauth://` URI**, the text inside the QR code, such as `otpauth://totp/School:ada@school.edu?secret=JBSWY3DPEHPK3PXP&issuer=School&algorithm=SHA256&digits=8&period=30`:

| Part | Rule |
| ---- | ---- |
| Scheme and type | `otpauth://totp/`, case-insensitive. `otpauth://hotp/` is refused: "counter-based (HOTP) authenticators aren't supported" |
| `secret` | Required, parsed as a base32 key above |
| `algorithm` | `SHA1` (default), `SHA256` or `SHA512`, case-insensitive |
| `digits` | `6` (default) or `8` |
| `period` | Whole seconds from `1` to `300`, default `30` |
| Label, `issuer`, others | Ignored |

The key is stored re-encoded as unpadded upper-case base32, so every accepted spelling of the same key is stored the same way.

### 4.2 Codes

`totp.Generate(key, settings, at)` implements RFC 6238 over RFC 4226 with `crypto/hmac`, `crypto/sha1`, `crypto/sha256`, `crypto/sha512` and `encoding/binary`; no new dependency. The counter is `floor(unix milliseconds / period)`, the code is the dynamically truncated HMAC modulo `10^digits`, zero-padded. It also returns the time until the code expires, `period - (unix milliseconds mod period)`, which is never zero: at a period boundary the new code has the whole period left.

The clock is injected: `CredentialService` takes `now func() time.Time` (`time.Now` in `serve.go`), and `Generate` takes the instant. Tests use the RFC 6238 Appendix B vectors for SHA1, SHA256 and SHA512 in 8 digits and their last six digits for 6, and check `remainingMs` on and around period boundaries.

## 5. API

Cookie authenticated, behind the terms check. DTOs live in `internal/handler/credential_types.go` and never carry ciphertext or the key.

### `GET /api/credentials`

`200` with `CredentialStatus`:

```json
{
  "credentials": {
    "email": "ada@school.edu",
    "passwordSet": true,
    "authenticatorSet": true,
    "authenticator": { "algorithm": "SHA1", "digits": 6, "period": 30 },
    "updatedAt": "2026-12-27T15:04:05Z"
  }
}
```

`credentials` is left out when nothing is saved, which is the main page's empty state. `passwordSet` and `authenticatorSet` are always `true` for a saved set (§1); they are there so the page can say what is saved without the API ever returning it.

### `PUT /api/credentials`

Body `{ "email", "password", "authenticator" }`: `email` up to 320 characters, `password` and `authenticator` write-only strings of 1 to 1024 characters. Saves or replaces the set and returns `200` with the `SavedCredentials` object above. `422` when the email is not one address, the password is empty or the authenticator is refused (§4.1).

### `DELETE /api/credentials`

Deletes the set. `204` whether or not one was saved.

### `POST /api/credentials/test`

Calls `CredentialService.Login`, the same method `get_credentials` calls, and returns `200` with exactly the tool's JSON:

```json
{ "email": "ada@school.edu", "password": "hunter2", "totp": { "code": "287082", "remainingMs": 21000 } }
```

`404` with "no school login is saved in sklcreds yet" when nothing is saved. It is a `POST` so nothing caches or prefetches it.

## 6. Main page

The route `/` (`src/app/home.Page.tsx`), titled **School login**, built from the shared design language. The page header stays visible in every state.

| State | Shows |
| ----- | ----- |
| Loading | `DetailListSkeleton` shaped like the saved view (five rows, then the Test row), in a `LoadingRegion` |
| Error | `QueryContent`'s `ErrorState` with Retry, titled "Couldn’t load your school login" |
| Empty | `EmptyState` with a key icon, "No school login saved", a one-line explanation and the **Add school login** button that opens the form |
| Saved | A `ListSection` "Saved" with Email (the address), Password and Authenticator ("Saved" badges), Codes (for example "6 digits · 30 s · SHA1") and Updated; the footer says the password and key are encrypted and never shown. Below it **Replace** (opens the form) and **Delete** (`ConfirmActionButton`). Then the "Test" section |

**Form** (`FormDialog`, the same for add and replace): School email, Password (`type="password"`) and Authenticator key (setup key or `otpauth://` link, no autocorrect or capitalization), all required. Replace's description says all three are needed again. A failed save shows `FormError` with the server's message and keeps the dialog open; success closes it and updates the cached `GET /api/credentials` from the response.

**Delete** asks "Delete your school login?" and says connected assistants will stop getting it; success clears the cached set.

**Test** is a `ListButtonRow` in its own section with the footer "Shows exactly what your AI assistant gets." Pressing it calls `POST /api/credentials/test` (spinner while pending) and shows the response as formatted JSON in a card: the password is replaced by `••••••••` until it is tapped, and tapping again hides it. A failure shows `FormError`. Replacing or deleting the login clears the result.

Query hooks live in `src/lib/queries/credentials.ts` (`useCredentials`, `useSaveCredentials`, `useDeleteCredentials`, `useTestCredentials`); API aliases in `src/lib/types/api.ts`.

## 7. Tests

- `internal/totp`: the RFC 6238 vectors for every algorithm in 6 and 8 digits, `remainingMs` at and around boundaries for 30 and 60 second periods, and parsing of base32 spellings, `otpauth://totp` URIs with every parameter, and every refusal.
- `internal/service`: save, replace, delete and not found against a handwritten repository fake and the real cipher; the stored ciphertext opens only with its own user and column; Login returns the code for the injected clock.
- `internal/handler`: every endpoint through `humatest`, including the empty status, `422` messages, `404` on Test, and that no response contains the key or ciphertext.
- `internal/mcpserver`: `get_credentials` output, the not-found message, and that the tool needs `sklcreds:read`.
