import { RepeatIcon } from "lucide-react";

import { Badge } from "@forthepeople/ui/components/ui/badge";
import { cn } from "@forthepeople/ui/lib/utils";

import { dateTileParts, eventWhenLabel } from "@/lib/calendar-format";
import type { EventKind } from "@/lib/event-status";
import type { Event } from "@/lib/types/calendar";

const kindBadges: Record<EventKind, { label: string; className: string }> = {
  cancelled: { label: "Cancelled", className: "bg-destructive/15 text-destructive" },
  invitation: {
    label: "Invitation",
    className: "event-tint text-foreground ring-1 ring-inset ring-event/40",
  },
  going: { label: "Going", className: "bg-success/15 text-success" },
  maybe: { label: "Maybe", className: "bg-warning/15 text-warning" },
  declined: { label: "Declined", className: "bg-secondary text-muted-foreground" },
  event: { label: "Event", className: "event-tint text-foreground" },
};

function DateTile({ event, cancelled }: { event: Event; cancelled: boolean }) {
  const tile = dateTileParts(event);

  return (
    <div
      aria-hidden="true"
      className="flex w-14 shrink-0 flex-col self-start overflow-hidden rounded-xl bg-card text-center ring-1 ring-border"
    >
      <span
        className={cn(
          "py-0.5 type-caption2 font-semibold tracking-wide uppercase",
          cancelled ? "bg-muted-foreground text-card" : "bg-event text-event-foreground",
        )}
      >
        {tile.month}
      </span>
      <span className="pt-1 type-title2 leading-none font-semibold">{tile.day}</span>
      <span className="pb-1.5 type-caption2 text-muted-foreground">{tile.weekday}</span>
    </div>
  );
}

export function EventHeader({
  event,
  kind,
  headingId,
}: {
  event: Event;
  kind: EventKind;
  headingId: string;
}) {
  const badge = kindBadges[kind];
  const cancelled = kind === "cancelled";

  return (
    <div className="flex gap-3">
      <DateTile event={event} cancelled={cancelled} />
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <Badge className={badge.className}>{badge.label}</Badge>
        <h3
          id={headingId}
          className={cn(
            "line-clamp-3 type-headline break-words",
            (cancelled || kind === "declined") && "line-through decoration-1",
          )}
        >
          {event.summary === "" ? "Untitled event" : event.summary}
        </h3>
        <span className="type-subheadline text-muted-foreground">{eventWhenLabel(event)}</span>
        {event.isRecurring ? (
          <span className="flex items-center gap-1 type-footnote text-muted-foreground">
            <RepeatIcon aria-hidden="true" className="size-3.5 shrink-0" />
            {event.recurrence === "" ? "Repeats" : event.recurrence}
          </span>
        ) : null}
      </div>
    </div>
  );
}
