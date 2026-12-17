import { MapPinIcon, VideoIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { useNow } from "@forthepeople/ui/lib/hooks/use-now";
import { cn } from "@forthepeople/ui/lib/utils";

import { safeHttpUrl } from "@/components/event-card/event-format";
import { eventColorStyle } from "@/lib/calendar-colors";
import { formatTimeRange } from "@/lib/calendar-format";
import type { Event } from "@/lib/types/calendar";
import { upNext } from "@/lib/up-next";

interface UpNextCardProps {
  events: readonly Event[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
}

export function UpNextCard({ events, calendarColors, onSelectEvent }: UpNextCardProps) {
  const now = new Date(useNow());
  const next = upNext(events, now);

  if (next === null) {
    return null;
  }

  const { event } = next;
  const conference = safeHttpUrl(event.conferenceUrl);
  const title = event.summary === "" ? "Untitled event" : event.summary;

  return (
    <section
      aria-label="Up next"
      style={eventColorStyle(calendarColors.get(event.calendarId))}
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
          {event.location === "" ? null : (
            <span className="flex max-w-full items-center gap-1 type-footnote text-muted-foreground">
              <MapPinIcon aria-hidden="true" className="size-3.5 shrink-0" />
              <span className="truncate">{event.location}</span>
            </span>
          )}
        </button>
        {conference === null ? null : (
          <Button
            asChild
            size="sm"
            className="relative z-1 shrink-0 rounded-full bg-event text-event-foreground hover:opacity-90"
          >
            <a href={conference.href} target="_blank" rel="noopener noreferrer">
              <VideoIcon aria-hidden="true" />
              Join
            </a>
          </Button>
        )}
      </div>
    </section>
  );
}
