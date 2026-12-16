import { DraftBlock } from "@/app/_components/calendar/time-grid-draft";
import { EventChip } from "@/components/event-chip";
import { formatTime, formatTimeRange } from "@/lib/calendar-format";
import { minutesToOffset } from "@/lib/calendar-layout";
import type { TimedPlacement } from "@/lib/calendar-layout";
import { MINUTE_MS, formatDateParam } from "@/lib/calendar-time";
import type { Event } from "@/lib/types/calendar";

const slotStepMinutes = 30;
const slotsPerHour = 60 / slotStepMinutes;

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
}: {
  hours: readonly Date[];
  onSelectSlot?: ((start: Date) => void) | undefined;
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
          className="block w-full text-left outline-none focus-visible:bg-accent"
          style={{ height: `calc(var(--hour-height) / ${slotsPerHour})` }}
        />
      );
    }),
  );
}

function PlacedEvent({
  placement,
  calendarColors,
  showTime,
  onSelectEvent,
}: {
  placement: TimedPlacement<Event>;
  calendarColors: ReadonlyMap<string, string>;
  showTime: boolean;
  onSelectEvent: (event: Event) => void;
}) {
  const width = 100 / placement.columns;
  const left = width * placement.column;
  const duration = Math.max(placement.end - placement.start, 20);
  const roomy = duration >= 45;

  return (
    <div
      className="absolute z-1 px-px pb-0.5"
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
        wrap={roomy}
        className="h-full items-start py-1"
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
  totalMinutes,
  wide,
  placements,
  nowMinutes,
  draft,
  calendarColors,
  onSelectEvent,
  onSelectSlot,
  onDraftChange,
}: {
  day: Date;
  hours: readonly Date[];
  totalMinutes: number;
  wide: boolean;
  placements: readonly TimedPlacement<Event>[];
  nowMinutes: number | null;
  draft: DraftMinutes | null;
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
  onSelectSlot?: ((start: Date) => void) | undefined;
  onDraftChange?: ((start: number, end: number) => void) | undefined;
}) {
  return (
    <div
      data-day-column
      className="relative border-l border-border/60"
      style={{ height: `calc(var(--hour-height) * ${hours.length})` }}
    >
      <SlotGrid hours={hours} onSelectSlot={onSelectSlot} />

      {hours.map((hour, index) =>
        index === 0 ? null : (
          <div
            key={hour.getTime()}
            aria-hidden="true"
            className="pointer-events-none absolute inset-x-0 border-t border-border/60"
            style={{ top: `calc(var(--hour-height) * ${index})` }}
          />
        ),
      )}

      {placements.map((placement) => (
        <PlacedEvent
          key={`${eventKey(placement.item)}-${formatDateParam(day)}`}
          placement={placement}
          calendarColors={calendarColors}
          showTime={wide && placement.columns === 1}
          onSelectEvent={onSelectEvent}
        />
      ))}

      {draft === null || onDraftChange === undefined ? null : (
        <DraftBlock
          start={draft.start}
          end={draft.end}
          total={totalMinutes}
          onChange={onDraftChange}
        />
      )}

      {nowMinutes === null ? null : <NowIndicator minutes={nowMinutes} />}
    </div>
  );
}
