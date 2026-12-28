# eml — Package tracking plan

A message that carries a shipping number shows a package card above its body: the carrier, where the package is, when it should arrive, the tracking number to copy and a button to the carrier's tracking page.

Changes: [reading.md](reading.md) (the bars above a message body in the thread view gain this card, after the code bar and before the calendar card).

## 1. The card

| Area         | Decision                                                                                                                                                                                                                            |
| ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Where        | Client only, in `lib/package-detection.ts`, `lib/package-carriers.ts` and `lib/package-stage.ts`, from the subject, the body text and the link addresses of the sanitized HTML parsed with `DOMParser`, which loads nothing. No API, schema or MCP change |
| Gate         | Only messages that mention tracking, shipping, a delivery, a package or a parcel are searched                                                                                                                                       |
| Self-evident | UPS `1Z…` (check digit), USPS 20 or 22 digits starting 91 to 95 (check digit, with or without the `420` ZIP prefix), Amazon `TBA` and 12 digits, and international post such as `RB123456785GB` (check digit; `US` is USPS)          |
| Need a name  | FedEx 12 or 15 digits and DHL 10 digits (check digits), and OnTrac, count only when the message names the carrier and a shipping word is within two lines, or when the number is in a link that names the carrier                     |
| Spaces       | Numbers printed in groups (`9400 1112 …`, `1Z 999 AA1 …`) are joined                                                                                                                                                                |
| Several      | One card per distinct number, at most 4                                                                                                                                                                                             |
| Stage        | Label created, On its way, Out for delivery, Delivered or Delivery problem, read from the subject first and then the first 15 lines. "Will be delivered" is not delivered. The fallback is On its way                                |
| Estimate     | The date the message gives after words such as "Estimated delivery", as written. Hidden once delivered                                                                                                                              |
| Honesty      | The card says "As of" the message's time, because the stage is what the message said, not live                                                                                                                                      |
| Look         | A header in the carrier's colors with a route of four stops. The truck drives to its stop when the card opens and pulses while the package moves; both are off with reduced motion                                                   |
| Privacy      | Nothing is sent to a carrier until the person taps **Track on …**                                                                                                                                                                   |

## 2. Later: live status and Notify

Not built yet. The card gains **Notify me**, which registers the number with a tracking service, keeps its live status on the server and sends a push notification when the stage changes. It needs a table, a scheduled check and an API key, so it ships as a DB PR and then an app PR.
