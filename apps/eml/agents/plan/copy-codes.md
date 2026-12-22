# Copy codes and passwords

When a message carries a verification code or a temporary password, the thread view shows it in a bar above the body with a **Copy** button that puts it on the device's clipboard. No more selecting digits inside the message frame on a phone.

Changes: [reading.md](reading.md) (the bars above a message body in the thread view gain this one, first, above the calendar card, unsubscribe and images bars).

## Behavior

| Area      | Decision                                                                                                                                                                                                                                                                           |
| --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Where     | Client only, in `lib/copyable-code.ts`, from the message subject and its body text (the plain text part, or the text of the sanitized HTML parsed with `DOMParser`, which loads nothing). No API, schema or MCP change                                                             |
| Codes     | A line with a code word (code, verification, verify, security, confirmation, login, sign in, one-time, access, authentication, 2FA, MFA, OTP, passcode, PIN) holds the code after that word, or one of the next two short lines does. The subject is checked first ("123456 is your code") |
| Shapes    | 4 to 8 digits, `123 456` or `123-456` (copied without the separator), uppercase letters and digits with at least one of each (5 to 10), or two dashed groups such as `7F3K-9QXZ`                                                                                                  |
| Not codes | Years (19xx, 20xx), numbers after `#`, `$`, `€` or `£`, decimals, times, dates, phone numbers, percentages and parts of addresses or URLs                                                                                                                                           |
| Passwords | Only when no code was found: `password: X` or `password is X` (temporary, new, initial and similar), 6 to 64 characters with at least one letter or digit, so masked `********` is skipped                                                                                        |
| Bar       | Key icon, "Code" or "Password", the value in a monospaced font, and a **Copy** button that shows **Copied** for a moment. A failed copy toasts and suggests selecting the value, which is selectable                                                                              |
