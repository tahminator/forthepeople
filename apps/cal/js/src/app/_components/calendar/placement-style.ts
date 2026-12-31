import { MIN_EVENT_MINUTES, minutesToOffset } from "@/lib/calendar-layout";
import type { TimedPlacement } from "@/lib/calendar-layout";

export function placementStyle({ start, end, column, columns }: TimedPlacement<unknown>) {
  const width = 100 / columns;

  return {
    top: minutesToOffset(start),
    height: minutesToOffset(Math.max(end - start, MIN_EVENT_MINUTES)),
    left: `${width * column}%`,
    width: `${width}%`,
  };
}
