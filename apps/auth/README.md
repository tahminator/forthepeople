# auth

One sign-in for every forthepeople app, at [auth.tahmid.io](https://auth.tahmid.io). auth is the only place that talks to Google: cal, eml, fin and sklcreds send people here to sign in and get back a one-time code, then keep their own sessions. It also holds the one allow-list: who can use which app, and who administers it.

- **Sign in once.** Signing in to one app signs you in to the others on that device without another Google screen.
- **Sign out everywhere on this device.** Signing out of any app, or here, signs you out of all of them on that device.
- **Per-app access.** A person can use some apps and not others, and be an admin of some.
- **People and access**, for admins: add someone, choose their apps and admins, or remove them. App admins manage only their apps.
- **Keeps the apps' keys**: each app fetches its `SECRET_KEY` (and cal and eml their Google client) from auth's in-cluster listener at startup, proving who it is with its Kubernetes service account.
- **Delete account** removes your access to every app, and every app erases what it keeps about you.

## Run locally

```sh
cp apps/auth/.env.example apps/auth/.env   # fill GOOGLE_* and SECRET_KEY
just auth dev
just auth seed-dev you@example.com          # a global admin with every app
```

Each app you run next to it needs only `SSO_URL=http://localhost:5176`, `SSO_INTERNAL_URL=http://localhost:8091` and `SSO_DEV_IDENTITY=true`; it fetches its `SECRET_KEY` from auth (`SSO_DEV_IDENTITIES=true` here). To keep data an app already encrypted, load its current key first: `just auth import-key <app> < key`. Register `http://localhost:5176/auth/google/callback` with your Google OAuth client.

See [AGENTS.md](AGENTS.md), [STYLEGUIDE.md](STYLEGUIDE.md) and [agents/plan/init.md](agents/plan/init.md).
