import { BusyBlocks } from "@/app/_components/calendar/busy-blocks";
import type { BusyMinutes } from "@/app/_components/calendar/busy-blocks";
import { DraftBlock } from "@/app/_components/calendar/time-grid-draft";
import { PlacedEvent } from "@/app/_components/calendar/time-grid-event";
import type { MoveEventHandler } from "@/app/_components/calendar/time-grid-event";
import { PlacedTask } from "@/app/_components/calendar/time-grid-task";
import { gridItemKey, timedForDay } from "@/app/_components/calendar/timed-items";
import { formatTime } from "@/lib/calendar-format";
import { minutesToOffset } from "@/lib/calendar-layout";
import { MINUTE_MS, formatDateParam } from "@/lib/calendar-time";
import type { DraftDragBegin } from "@/lib/hooks/use-draft-drag";
import type { Event, Task } from "@/lib/types/calendar";

const slotStepMinutes = 30;
const slotsPerHour = 60 / slotStepMinutes;

export { busyForDay } from "@/app/_components/calendar/busy-blocks";
export type { MoveEventHandler } from "@/app/_components/calendar/time-grid-event";

export interface DraftMinutes {
  start: number;
  end: number;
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

export function DayColumn({
  day,
  hours,
  wide,
  events,
  tasks,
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
  events: readonly Event[];
  tasks: readonly Task[];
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

      {timedForDay(events, tasks, day).map((placement) => {
        const { item } = placement;
        const key = `${gridItemKey(item)}-${formatDateParam(day)}`;

        return item.kind === "task" ? (
          <PlacedTask key={key} placement={placement} task={item.task} />
        ) : (
          <PlacedEvent
            key={key}
            placement={{ ...placement, item: item.event }}
            calendarColors={calendarColors}
            showTime={wide && placement.columns === 1}
            narrow={!wide || placement.columns > 2}
            onSelectEvent={onSelectEvent}
            onMoveEvent={onMoveEvent?.(item.event)}
          />
        );
      })}

      {draft === null || onDraftDragStart === undefined ? null : (
        <DraftBlock start={draft.start} end={draft.end} onDragStart={onDraftDragStart} />
      )}

      {nowMinutes === null ? null : <NowIndicator minutes={nowMinutes} />}
    </div>
  );
}
