import { cn } from "@forthepeople/ui/lib/utils";

import { EventChip } from "@/components/event-chip";
import { formatTimeRange } from "@/lib/calendar-format";
import { minutesToOffset } from "@/lib/calendar-layout";
import type { TimedPlacement } from "@/lib/calendar-layout";
import { useEventDrag } from "@/lib/hooks/use-event-drag";
import type { DragTarget } from "@/lib/hooks/use-event-drag";
import { useGridZoom } from "@/lib/hooks/use-grid-zoom";
import type { Event } from "@/lib/types/calendar";

export type MoveEventHandler = (event: Event, target: DragTarget) => void;

export function PlacedEvent({
  placement,
  calendarColors,
  showTime,
  narrow,
  onSelectEvent,
  onMoveEvent,
}: {
  placement: TimedPlacement<Event>;
  calendarColors: ReadonlyMap<string, string>;
  showTime: boolean;
  narrow: boolean;
  onSelectEvent: (event: Event) => void;
  onMoveEvent: MoveEventHandler | undefined;
}) {
  const zoom = useGridZoom();
  const drag = useEventDrag(
    { start: new Date(placement.item.start), end: new Date(placement.item.end) },
    onMoveEvent === undefined
      ? undefined
      : (target) => {
          onMoveEvent(placement.item, target);
        },
  );
  const width = 100 / placement.columns;
  const left = width * placement.column;
  const duration = Math.max(placement.end - placement.start, 20);
  const roomy = duration * zoom >= 45;

  return (
    <div
      {...drag}
      className={cn(
        "absolute z-1 min-h-[calc(15*var(--type-unit))] px-px pb-0.5",
        onMoveEvent !== undefined && "touch-manipulation select-none [-webkit-touch-callout:none]",
      )}
      style={{
        top: minutesToOffset(placement.start),
        height: minutesToOffset(duration),
        left: `${left}%`,
        width: `${width}%`,
      }}
    >
      <EventChip
        event={placement.item}
        color={calendarColors.get(placement.item.calendarId)}
        timeLabel={
          roomy && showTime
            ? formatTimeRange(new Date(placement.item.start), new Date(placement.item.end))
            : undefined
        }
        compact
        wrap={roomy || narrow}
        narrow={narrow}
        className={roomy ? "h-full items-start py-1" : "h-full items-start py-0"}
        onClick={() => {
          onSelectEvent(placement.item);
        }}
      />
    </div>
  );
}
