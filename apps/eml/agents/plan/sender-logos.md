# Sender logos

Each list row shows a round sender avatar left of the text, like a contact photo. Changes the row description in [reading.md](reading.md) "Inbox".

## Lookup

`GET /api/sender-logos/{domain}` returns the logo for a sender's email domain, or 404 when there is none. `SenderLogoService` tries, in order:

1. The BIMI record at `default._bimi.<domain>`, then at the organizational domain (`publicsuffix.EffectiveTLDPlusOne`, so `email.shop.co.uk` falls back to `shop.co.uk`). The `l=` location must be https. The SVG is passed through `sanitize.SVG`, which keeps an allow-list of shape, gradient, clip, mask, text and style elements and presentation attributes, keeps only `#` references and `url(#…)`, and drops scripts, event handlers, `foreignObject`, `image`, doctypes and any external reference. A document that does not parse or has a root other than `svg` counts as no logo.
2. `https://<organizational domain>/apple-touch-icon.png`, then `/favicon.ico`, accepted only when the bytes sniff as a raster image.

Personal mail providers (gmail.com, outlook.com, icloud.com and the like) never get a logo, since their senders are people. Fetches go through `mail.NewDialer` with `mail.PublicAddressesOnly`, https only, at most 3 redirects and 1 MB.

Results are cached in memory per domain: hits for 7 days, misses for 12 hours, up to 4096 domains, with concurrent requests for one domain sharing a lookup and at most 8 lookups at a time. There is no table; a restart only costs a fresh lookup. Responses carry `Cache-Control: private, max-age=604800`, `nosniff` and a sandboxing CSP.

## Client

`SenderAvatar` always renders a 40 px circle with the sender's initials on a color picked from a hash of the address, so the slot never shifts. The logo `<img>` sits on a white circle above it. `lib/sender-logos.ts` keeps each domain's last outcome in localStorage (`logo`, `icon` for images narrower than 64 px which are drawn smaller and centered, or `none`): a known logo shows immediately from the browser cache, an unknown one fades in once it loads, and a known miss sends no request until its 12 hours pass. In Sent the avatar is the first recipient's.

With the avatar in the leading slot, the unread dot sits just left of the received time, and the hairlines between rows run the full width of the card inside its 16 px side margins.
