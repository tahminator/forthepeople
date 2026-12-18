import { cn } from "@forthepeople/ui/lib/utils";

import { BusyBlocks } from "@/app/_components/calendar/busy-blocks";
import type { BusyMinutes } from "@/app/_components/calendar/busy-blocks";
import { DraftBlock } from "@/app/_components/calendar/time-grid-draft";
import { EventChip } from "@/components/event-chip";
import { formatTime, formatTimeRange } from "@/lib/calendar-format";
import { minutesToOffset } from "@/lib/calendar-layout";
import type { TimedPlacement } from "@/lib/calendar-layout";
import { MINUTE_MS, formatDateParam } from "@/lib/calendar-time";
import type { DraftDragBegin } from "@/lib/hooks/use-draft-drag";
import { useEventDrag } from "@/lib/hooks/use-event-drag";
import type { DragTarget } from "@/lib/hooks/use-event-drag";
import type { Event } from "@/lib/types/calendar";

const slotStepMinutes = 30;
const slotsPerHour = 60 / slotStepMinutes;

export { busyForDay } from "@/app/_components/calendar/busy-blocks";

export interface DraftMinutes {
  start: number;
  end: number;
}

export function eventKey(event: Event): string {
  return event.id === "" ? event.externalId : event.id;
}

function NowIndicator({ minutes }: { minutes: number }) {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-x-0 z-3 flex items-center"
      style={{ top: minutesToOffset(minutes) }}
    >
      <span className="-ml-1.5 size-3 -translate-y-px rounded-full bg-destructive" />
      <span className="h-0.5 flex-1 -translate-y-px bg-destructive" />
    </div>
  );
}

function SlotGrid({
  hours,
  onSelectSlot,
  onDragStart,
}: {
  hours: readonly Date[];
  onSelectSlot?: ((start: Date) => void) | undefined;
  onDragStart?: DraftDragBegin | undefined;
}) {
  if (onSelectSlot === undefined) {
    return null;
  }

  return hours.flatMap((hour) =>
    Array.from({ length: slotsPerHour }, (_slot, slotIndex) => {
      const slot = new Date(hour.getTime() + slotIndex * slotStepMinutes * MINUTE_MS);

      return (
        <button
          key={slot.getTime()}
          type="button"
          aria-label={`New event at ${formatTime(slot)}`}
          onClick={() => {
            onSelectSlot(slot);
          }}
          onPointerDown={(event) => {
            onDragStart?.(event, "create");
          }}
          className="block w-full text-left outline-none select-none [-webkit-touch-callout:none] focus-visible:bg-accent"
          style={{ height: `calc(var(--hour-height) / ${slotsPerHour})` }}
        />
      );
    }),
  );
}

export type MoveEventHandler = (event: Event, target: DragTarget) => void;

function PlacedEvent({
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
  const roomy = duration >= 45;

  return (
    <div
      {...drag}
      className={cn(
        "absolute z-1 px-px pb-0.5",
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

export function DayColumn({
  day,
  hours,
  wide,
  placements,
  nowMinutes,
  draft,
  busy,
  calendarColors,
  onSelectEvent,
  onSelectSlot,
  onDraftDragStart,
  onMoveEvent,
}: {
  day: Date;
  hours: readonly Date[];
  wide: boolean;
  placements: readonly TimedPlacement<Event>[];
  nowMinutes: number | null;
  draft: DraftMinutes | null;
  busy: readonly BusyMinutes[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
  onSelectSlot?: ((start: Date) => void) | undefined;
  onDraftDragStart?: DraftDragBegin | undefined;
  onMoveEvent?: ((event: Event) => MoveEventHandler | undefined) | undefined;
}) {
  return (
    <div
      data-day-column
      className="relative border-l border-border/40"
      style={{ height: `calc(var(--hour-height) * ${hours.length})` }}
    >
      <SlotGrid hours={hours} onSelectSlot={onSelectSlot} onDragStart={onDraftDragStart} />

      {hours.map((hour, index) =>
        index === 0 ? null : (
          <div
            key={hour.getTime()}
            aria-hidden="true"
            className="pointer-events-none absolute inset-x-0 border-t border-border/40"
            style={{ top: `calc(var(--hour-height) * ${index})` }}
          />
        ),
      )}

      <BusyBlocks busy={busy} />

      {placements.map((placement) => (
        <PlacedEvent
          key={`${eventKey(placement.item)}-${formatDateParam(day)}`}
          placement={placement}
          calendarColors={calendarColors}
          showTime={wide && placement.columns === 1}
          narrow={!wide || placement.columns > 2}
          onSelectEvent={onSelectEvent}
          onMoveEvent={onMoveEvent?.(placement.item)}
        />
      ))}

      {draft === null || onDraftDragStart === undefined ? null : (
        <DraftBlock start={draft.start} end={draft.end} onDragStart={onDraftDragStart} />
      )}

      {nowMinutes === null ? null : <NowIndicator minutes={nowMinutes} />}
    </div>
  );
}
