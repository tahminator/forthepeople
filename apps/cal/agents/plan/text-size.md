# cal — Text size plan

Let a user make every piece of text in cal larger or smaller than the device's text size, without changing the device setting.

This plan changes these sections of earlier plans:

- init.md §1.5: Settings gains a **Text size** section below Appearance.

## 1. Decisions

| Topic       | Decision                                                                                                                                   | Why                                                          |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------ |
| Default     | **Use system size** on: text follows iOS Dynamic Type through `-apple-system-body`, or the browser's default font size elsewhere           | Matches every other app on the device                        |
| Steps       | Seven fixed steps on a slider: 80%, 90%, 100%, 115%, 130%, 150% and 175% of the system size                                                | Few enough to tell apart, large enough for low-vision users  |
| Mechanism   | The step sets `--type-scale` on the root element; `--type-unit` multiplies it in, so every `type-*` utility rescales. Spacing is unchanged | One variable, no per-component work                          |
| Persistence | `localStorage` key `cal-text-size` (`system` or the step), read on load and applied in a layout effect before the first paint             | Per device, like the theme; a phone and a laptop differ      |

## 2. Settings

The **Text size** section has a **Use system size** switch. Turning it off shows a slider between a small and a large "A", starting at 100%. A preview row below shows a subject and a line of body text at the chosen size; the whole app rescales as the slider moves.
