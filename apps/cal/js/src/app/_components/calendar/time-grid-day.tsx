import { EventChip } from "@/components/event-chip";
import { formatTime } from "@/lib/calendar-format";
import { minutesToOffset } from "@/lib/calendar-layout";
import type { TimedPlacement } from "@/lib/calendar-layout";
import { MINUTE_MS, formatDateParam } from "@/lib/calendar-time";
import type { Event } from "@/lib/types/calendar";

const slotStepMinutes = 30;
const slotsPerHour = 60 / slotStepMinutes;

export function eventKey(event: Event): string {
  return event.id === "" ? event.externalId : event.id;
}

function NowIndicator({ minutes }: { minutes: number }) {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-x-0 z-10 flex items-center"
      style={{ top: minutesToOffset(minutes) }}
    >
      <span className="-ml-1 size-2 rounded-full bg-destructive" />
      <span className="h-0.5 flex-1 bg-destructive" />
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
          className="block w-full text-left outline-none hover:bg-accent/50 focus-visible:bg-accent"
          style={{ height: `calc(var(--hour-height) / ${slotsPerHour})` }}
        />
      );
    }),
  );
}

export function DayColumn({
  day,
  hours,
  placements,
  nowMinutes,
  calendarColors,
  onSelectEvent,
  onSelectSlot,
}: {
  day: Date;
  hours: readonly Date[];
  placements: readonly TimedPlacement<Event>[];
  nowMinutes: number | null;
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
  onSelectSlot?: ((start: Date) => void) | undefined;
}) {
  return (
    <div
      className="relative border-l border-border/50"
      style={{ height: `calc(var(--hour-height) * ${hours.length})` }}
    >
      <SlotGrid hours={hours} onSelectSlot={onSelectSlot} />

      {hours.map((hour, index) => (
        <div
          key={hour.getTime()}
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-0 border-t border-border/40"
          style={{ top: `calc(var(--hour-height) * ${index})` }}
        />
      ))}

      {placements.map((placement) => {
        const width = 100 / placement.columns;
        const left = width * placement.column;
        const duration = Math.max(placement.end - placement.start, 20);
        const startLabel = formatTime(new Date(placement.item.start));

        return (
          <div
            key={`${eventKey(placement.item)}-${formatDateParam(day)}`}
            className="absolute z-1 px-0.5 py-px"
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
              timeLabel={duration >= 45 ? startLabel : undefined}
              compact
              className="h-full items-start py-1"
              onClick={() => {
                onSelectEvent(placement.item);
              }}
            />
          </div>
        );
      })}

      {nowMinutes === null ? null : <NowIndicator minutes={nowMinutes} />}
    </div>
  );
}
