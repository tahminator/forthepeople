import { minutesToOffset } from "@/lib/calendar-layout";
import { dayRange, minutesIntoDay, overlaps } from "@/lib/calendar-time";
import type { DateRange } from "@/lib/calendar-time";

export interface BusyMinutes {
  start: number;
  end: number;
  label: string;
}

export interface BusyRange extends DateRange {
  label: string;
}

export function busyForDay(busy: readonly BusyRange[] | undefined, day: Date): BusyMinutes[] {
  const bounds = dayRange(day);

  return (busy ?? [])
    .filter((range) => overlaps(range, bounds))
    .map((range) => ({
      start: minutesIntoDay(range.start, day),
      end: minutesIntoDay(range.end, day),
      label: range.label,
    }));
}

export function BusyBlocks({ busy }: { busy: readonly BusyMinutes[] }) {
  return busy.map((block) => (
    <div
      key={`${block.label}-${block.start}`}
      aria-hidden="true"
      className="pointer-events-none absolute inset-x-0.5 overflow-hidden rounded-md busy-stripes px-1 pt-0.5 type-caption2 font-medium text-muted-foreground"
      style={{
        top: minutesToOffset(block.start),
        height: minutesToOffset(Math.max(block.end - block.start, 15)),
      }}
    >
      {block.label}
    </div>
  ));
}
