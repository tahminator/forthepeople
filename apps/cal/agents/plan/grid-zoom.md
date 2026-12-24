# cal — Grid zoom plan

Pinch the hour grid with two fingers to make the hours taller or shorter in the Day, 3 Day and Week views.

This plan changes these sections of earlier plans:

- navigation.md §3: the hour height is no longer fixed.

## 1. Behavior

- Only the hour height changes. Column widths, text, the day headers and the all-day row keep their size.
- The time between the fingers stays under them: the page scrolls as the grid grows, and moving both fingers together scrolls it.
- An hour ranges from 45% of its normal height, where a whole day fits on a phone, to 300%. Pinching past either end resists, then springs back on release (no spring with reduced motion).
- The zoom is shared by the three views and kept per device in `localStorage` (`cal-grid-zoom`). It multiplies with the text size ([text-size.md](text-size.md)).
- Event chips decide whether they have room for wrapped titles and times from their zoomed height, updated when the fingers lift. A chip is never shorter than one line of text.
- A second finger cancels a pending long press, a day swipe or pull to refresh. An event or block already being dragged keeps the gesture, and the grid doesn't zoom.

## 2. Implementation

- `src/lib/grid-zoom.ts` holds the limits and the stored value. The zoom is the `--grid-zoom` custom property on the root element, a factor in `--hour-height`, so a pinch repaints without rendering React.
- `src/lib/hooks/use-pinch-zoom.ts` listens for non-passive touch events on the grid, because `touch-action: pan-y` alone would let two fingers scroll the page.
- Trackpad pinches are not handled; the browser zooms the page as before.
