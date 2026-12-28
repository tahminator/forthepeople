import { MapPinIcon } from "lucide-react";

import { useNow } from "@forthepeople/ui/lib/hooks/use-now";
import { cn } from "@forthepeople/ui/lib/utils";

import { UpNextAction } from "@/app/_components/calendar/up-next-action";
import { eventColorStyle } from "@/lib/calendar-colors";
import { formatTimeRange } from "@/lib/calendar-format";
import { useUpNextPlace } from "@/lib/hooks/use-up-next-place";
import type { Event } from "@/lib/types/calendar";
import { upNext } from "@/lib/up-next";
import type { UpNext } from "@/lib/up-next";

interface UpNextCardProps {
  events: readonly Event[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
}

export function UpNextCard({ events, calendarColors, onSelectEvent }: UpNextCardProps) {
  const now = new Date(useNow());
  const next = upNext(events, now);

  return next === null ? null : (
    <UpNextContent
      next={next}
      now={now}
      color={calendarColors.get(next.event.calendarId)}
      onSelectEvent={onSelectEvent}
    />
  );
}

interface UpNextContentProps {
  next: UpNext;
  now: Date;
  color: string | undefined;
  onSelectEvent: (event: Event) => void;
}

function UpNextContent({ next, now, color, onSelectEvent }: UpNextContentProps) {
  const { event } = next;
  const { trip, line } = useUpNextPlace(event, now);
  const title = event.summary === "" ? "Untitled event" : event.summary;

  return (
    <section
      aria-label="Up next"
      style={eventColorStyle(color)}
      className="relative overflow-hidden rounded-[26px] bg-card"
    >
      <div aria-hidden="true" className="absolute inset-0 event-tint" />
      <div className="relative flex items-end gap-3 p-4">
        <button
          type="button"
          onClick={() => {
            onSelectEvent(event);
          }}
          className="flex min-w-0 flex-1 flex-col items-start gap-1 text-left outline-none after:absolute after:inset-0 after:rounded-[26px] focus-visible:after:ring-4 focus-visible:after:ring-ring/35"
        >
          <span className="flex items-center gap-2 type-footnote font-semibold">
            <span
              aria-hidden="true"
              className={cn("size-2 rounded-full bg-event", next.ongoing && "animate-pulse")}
            />
            <span className="text-muted-foreground uppercase">
              {next.ongoing ? "Happening now" : "Up next"}
            </span>
          </span>
          <span className="line-clamp-2 type-title3 font-semibold">{title}</span>
          <span className="type-subheadline text-muted-foreground tabular-nums">
            {next.label} · {formatTimeRange(new Date(event.start), new Date(event.end))}
          </span>
          {line === "" ? null : (
            <span className="flex max-w-full items-center gap-1 type-footnote text-muted-foreground">
              <MapPinIcon aria-hidden="true" className="size-3.5 shrink-0" />
              <span className="truncate">{line}</span>
            </span>
          )}
        </button>
        <UpNextAction event={event} trip={trip} />
      </div>
    </section>
  );
}
