# cal — Leave alerts plan

Tell the user when to leave for an event with a location, and send a push notification a set time before that. Trips are planned from the home address in Settings with Google's Routes API. Depends on [notifications.md](notifications.md) (Web Push and the per-account switch) and [views.md](views.md) (the event view). Changes the Settings → Notifications page in [notifications.md](notifications.md) §4.

## 1. Decisions

| Topic              | Decision                                                                                                                                                                                                                         | Why                                                             |
| ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| Origin             | The home address in Settings (`users.home_address`). No device location: a PWA can't read it in the background, and Tahmid chose home only                                                                                     | Predictable, no location permission                             |
| Routing            | Google Routes API `computeRoutes` with field mask `routes.duration`, key `ROUTES_API_KEY`. Without a key the feature is off and the UI hides it                                                                                  | Transit with arrival times, one request per trip                |
| Modes              | `subway` (TRANSIT, `allowedTravelModes: [SUBWAY]`), `transit` (any TRANSIT), `drive` (DRIVE, `TRAFFIC_AWARE`), `walk`, `bike`, and `off` per event. Transit asks for `arrivalTime` = the event start; the others route for now  | Subway is the New York default                                  |
| Per-event mode     | `event_trips.travel_mode`, NULL follows `users.travel_mode` (default `subway`). Stored only in cal, never written to Google                                                                                                      | Travel is cal metadata                                          |
| Which events       | Timed, not cancelled, not declined, in a visible calendar of an account with notifications on, with a location that isn't a URL, and a home address set. Events with a video link (conferencing or a URL as location) are off unless the user picks a mode for that event. No Routes call is ever made for an event without a routable location | The same scope as reminders, and no API calls for online meetings |
| Recompute          | `TravelScheduler` on `TRAVEL_CRON` (default every minute, or `off`) routes events starting within 4 hours whose route is missing, older than 15 minutes, or for another location, start, home or mode; at most 50 per sweep. The event view routes on demand within 7 days | Picks up delays and edits without routing far-off events often |
| Alert              | Claimed once per start time with `UPDATE event_trips SET alerted_start_at = e.start_at … RETURNING` when `start − travel − users.leave_minutes ≤ now`. A claim more than 5 minutes past the leave time, or after the start, is not sent | At most once, and a moved event alerts again                     |
| Lead time          | `users.leave_minutes`: Off (NULL), 0, 5, 10 (default), 15, 20 or 30                                                                                                                                                             | Configurable in Settings                                        |
| Content            | Title "Leave in 10 min: Dinner" or "Leave now: Dinner"; body "32 min by subway · starts 19:30 · <location>". With previews off: "Time to leave soon" and the account address. `tag` `leave-<eventId>`, opens the event          | Same privacy rule as reminders                                  |

## 2. Data

Migrations `000014_add_users_travel` (`leave_minutes`, `travel_mode`, `home_address` on `users`) and `000015_create_event_trips` (one row per event: `travel_mode`, `travel_seconds`, `routed_origin`, `routed_location`, `routed_start_at`, `routed_mode`, `routed_at`, `alerted_start_at`). `travel_seconds` NULL with `routed_at` set means no route was found.

## 3. API

| Method and path                 | Body                                                  | Response                                                                                                     |
| ------------------------------- | ----------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| `GET /api/travel/settings`      |                                                       | `{ enabled, leaveMinutes, travelMode, homeAddress }`                                                         |
| `PATCH /api/travel/settings`    | `{ leaveMinutes?, travelMode?, homeAddress? }` (`-1` turns alerts off) | Same shape                                                                                  |
| `GET /api/events/{id}/trip`     |                                                       | `{ eventId, mode, override, status, travelSeconds?, leaveAt?, routedAt? }`; `status` is `ready`, `no-route`, `needs-home`, `not-routable`, `off`, `online`, `pending` or `unavailable` |
| `GET /api/travel/places?input=` |                                                       | `{ items: [{ text, mainText, secondaryText }] }` from Places API (New) Autocomplete on the same key; empty below 3 characters; `503` without a key |
| `PUT /api/events/{id}/trip`     | `{ mode }`, `default` clears the event's own choice   | The trip, routed again                                                                                       |

## 4. Frontend

- Event view: a row under the location with the mode's icon, "Leave by 7:28 PM" and "32 min by subway", a **Directions** button that opens Google Maps directions from home with the chosen mode (`https://www.google.com/maps/dir/?api=1&origin=…&destination=…&travelmode=…`), and a compact mode select (Subway, Bus & subway, Drive, Walk, Bike, Off). Choosing the default mode clears the override. Online meetings show "Online meeting" with the select on Off until a mode is picked. Future timed events with no location show "Add a location to see when to leave" without calling the server. Hidden for URL locations, past events and when the server has no key. "Add your home address" links to Settings → Places.
- Settings → Preferences → **Places**: a Home section (room for more saved places later, such as work) with one inline address field. Suggestions open in a list right under the field as you type (debounced, from 3 characters); picking one or leaving the field saves it. **Remove home address** clears it. `/settings/home` redirects here.
- Create and edit event: the location field is the same inline address field, so event locations get suggestions too. Suggestions only show when the server has a key.
- Settings → Notifications: a **Leave alerts** section with **Alert me** (Off, When it's time to leave, 5–30 minutes before) and **Usually get there by**.

## 5. Tests

Routing from home with the effective mode, statuses (no key, off, no location, meeting link, all day, past, no home, beyond a week, no route), reuse of a fresh route and rerouting after a home change, mode and settings validation, the sweep routing due trips and sending only claims marked to send, the message with and without previews, and the Routes request per mode and its errors.
