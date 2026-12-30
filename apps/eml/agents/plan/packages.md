# eml — Package tracking plan

A message that carries a shipping number shows a package card above its body: the carrier, where the package is, when it should arrive, the tracking number to copy and a button to the carrier's tracking page.

Changes: [reading.md](reading.md) (the bars above a message body in the thread view gain this card, after the code bar and before the calendar card).

| Area         | Decision                                                                                                                                                                                                                            |
| ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Detection    | On the client, in `lib/package-detection.ts`, `lib/package-carriers.ts` and `lib/package-stage.ts`, from the subject, the plain text, and the text and link addresses of the sanitized HTML parsed with `DOMParser`, which loads nothing. Both versions are searched because some senders glue the number to the next word in the plain text (`986578788855Package sent`). |
| Gate         | Only messages that mention tracking, shipping, a delivery, a package or a parcel are searched                                                                                                                                       |
| Self-evident | UPS `1Z…` (check digit), USPS 20 or 22 digits starting 91 to 95 (check digit, with or without the `420` ZIP prefix), Amazon `TBA` and 12 digits, and international post such as `RB123456785GB` (check digit; `US` is USPS)          |
| Need a name  | FedEx 12 or 15 digits and DHL 10 digits (check digits), and OnTrac, count only when the message names the carrier and a shipping word is within two lines, or when the number is in a link that names the carrier                     |
| Spaces       | Numbers printed in groups (`9400 1112 …`, `1Z 999 AA1 …`) are joined                                                                                                                                                                |
| Several      | One card per distinct number, at most 4                                                                                                                                                                                             |
| Stage        | Label created, On its way, Out for delivery, Delivered or Delivery problem, read from the subject first and then the first 15 lines. "Will be delivered" is not delivered. The fallback is On its way                                |
| Estimate     | The date the message gives after words such as "Estimated delivery" or "should be delivered by", in words or digits, as written. Hidden once delivered                                                                                                                              |
| Honesty      | A live card says "Updated 5m ago". Any other card says "As of" the message's time and shows a warning, "Not live, this is what the email said", with the reason: the carrier is not supported (ask the developer to add it), this server has no key for it, the carrier has no updates yet, or it could not be reached (with Retry)                                                                                                                                      |
| Look         | A header in the carrier's colors with a route of four stops. The truck drives to its stop when the card opens and pulses while the package moves; both are off with reduced motion                                                   |
| Privacy      | Opening a message with a shipping number sends that number, and nothing else, from the server to its carrier. The terms say so                                                                                                                                                                   |

## Live status

`GET /api/packages/{carrier}/{number}` asks the package's carrier and answers `tracking` (`live`, `no_updates`, `not_configured` or `unsupported`), `stage`, `estimatedOn`, `events` (newest first, at most 30) and `checkedAt`. The card replaces the stage and date read from the message with this answer and lists the three latest events. There is no table and no push notification.

| Area      | Decision                                                                                                                                                                                                 |
| --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Interface | `parcel.Provider` has one method, `Status(ctx, number)`. Each carrier is a package under `internal/parcel`, and `newParcelProviders` in `parcel.go` lists them                                            |
| FedEx     | Track API, `POST /track/v1/trackingnumbers`. FedEx reuses numbers, so the shipment with the newest scan wins                                                                                              |
| UPS       | Tracking API, `GET /api/track/v1/details/{number}`                                                                                                                                                       |
| DHL       | Shipment Tracking - Unified, `GET /track/shipments`. The free tier allows 250 lookups a day                                                                                                              |
| USPS      | Unsupported. Since April 2026 [USPS](https://www.usps.com/business/api-access.htm) gives tracking access only to the shipper and companies the shipper authorizes, not to the person receiving a package |
| Others    | Amazon, OnTrac and international post have no provider                                                                                                                                                     |
| Cache     | In memory, 15 minutes, or a day once delivered. Failures are not cached. 120 lookups an hour per user (`RateLimitScope` `package`)                                                                       |

To add a carrier, implement `parcel.Provider`, read its key in `internal/config` and add it to `newParcelProviders`.

Configuration: `FEDEX_CLIENT_ID` and `FEDEX_CLIENT_SECRET`, `UPS_CLIENT_ID` and `UPS_CLIENT_SECRET`, and `DHL_API_KEY`. All are optional; a carrier without its key answers `not_configured`. An ID without its secret, or the reverse, fails startup.
