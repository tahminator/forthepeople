import { AlignLeftIcon, MapPinIcon, RepeatIcon, VideoIcon } from "lucide-react";
import type { ReactNode } from "react";
import { useId } from "react";

import { Badge } from "@forthepeople/ui/components/ui/badge";
import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import {
  dateTile,
  descriptionPreview,
  eventKind,
  eventWhen,
  mapsHref,
  safeHttpUrl,
} from "@/app/threads/_components/calendar-event-format";
import type { EventKind } from "@/app/threads/_components/calendar-event-format";
import { CalendarEventGuests } from "@/app/threads/_components/calendar-event-guests";
import type { CalendarEvent } from "@/lib/types/api";

const googleFill = "bg-[#1a73e8] text-white dark:bg-[#8ab4f8] dark:text-[#202124]";
const googleTint = "bg-[#1a73e8]/10 text-[#1a73e8] dark:bg-[#8ab4f8]/15 dark:text-[#8ab4f8]";

const kindBadges: Record<EventKind, { label: string; className: string }> = {
  cancelled: { label: "Cancelled", className: "bg-destructive/15 text-destructive" },
  updated: { label: "Updated", className: "bg-warning/15 text-warning" },
  reply: { label: "Reply", className: googleTint },
  invitation: { label: "Invitation", className: googleTint },
  event: { label: "Event", className: googleTint },
};

interface CalendarEventCardProps {
  event: CalendarEvent;
  subject: string;
}

function DateTile({ event, cancelled }: { event: CalendarEvent; cancelled: boolean }) {
  const tile = dateTile(event);

  return (
    <div
      aria-hidden="true"
      className="flex w-14 shrink-0 flex-col self-start overflow-hidden rounded-xl bg-card text-center ring-1 ring-border"
    >
      <span
        className={cn(
          "py-0.5 type-caption2 font-semibold tracking-wide uppercase",
          cancelled ? "bg-muted-foreground text-card" : googleFill,
        )}
      >
        {tile.month}
      </span>
      <span className="pt-1 type-title2 leading-none font-semibold">{tile.day}</span>
      <span className="pb-1.5 type-caption2 text-muted-foreground">{tile.weekday}</span>
    </div>
  );
}

function EventHeader({
  event,
  kind,
  headingId,
}: {
  event: CalendarEvent;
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
            cancelled && "line-through decoration-1",
          )}
        >
          {event.summary === "" ? "Untitled event" : event.summary}
        </h3>
        <span className="type-subheadline text-muted-foreground">{eventWhen(event)}</span>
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

function JoinButton({ url }: { url: URL }) {
  const meet = url.hostname === "meet.google.com";

  return (
    <div className="flex flex-col items-start gap-1">
      <Button asChild className={cn("rounded-full", googleFill)}>
        <a href={url.href} target="_blank" rel="noopener noreferrer">
          <VideoIcon aria-hidden="true" />
          {meet ? "Join with Google Meet" : "Join meeting"}
        </a>
      </Button>
      <span className="max-w-full truncate pl-1 type-caption1 text-muted-foreground">
        {`${url.hostname}${url.pathname === "/" ? "" : url.pathname}`}
      </span>
    </div>
  );
}

function DetailRow({ icon, children }: { icon: ReactNode; children: ReactNode }) {
  return (
    <div className="flex gap-3 [&>svg]:mt-0.5 [&>svg]:size-5 [&>svg]:shrink-0 [&>svg]:text-muted-foreground">
      {icon}
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  );
}

function LocationRow({ location, conference }: { location: string; conference: URL | null }) {
  const url = safeHttpUrl(location);

  if (location === "" || (url !== null && url.href === conference?.href)) {
    return null;
  }

  return (
    <DetailRow icon={<MapPinIcon aria-hidden="true" />}>
      <a
        href={url === null ? mapsHref(location) : url.href}
        target="_blank"
        rel="noopener noreferrer"
        className="line-clamp-2 type-subheadline break-words text-[#1a73e8] dark:text-[#8ab4f8]"
      >
        {location}
      </a>
    </DetailRow>
  );
}

function DescriptionRow({ description }: { description: string }) {
  const preview = descriptionPreview(description);

  if (preview === "") {
    return null;
  }

  return (
    <DetailRow icon={<AlignLeftIcon aria-hidden="true" />}>
      <p className="line-clamp-4 type-footnote break-words whitespace-pre-line text-muted-foreground">
        {preview}
      </p>
    </DetailRow>
  );
}

export function CalendarEventCard({ event, subject }: CalendarEventCardProps) {
  const headingId = useId();
  const kind = eventKind(event, subject);
  const conference = safeHttpUrl(event.conferenceUrl);

  return (
    <section
      aria-labelledby={headingId}
      className="overflow-hidden rounded-2xl bg-card ring-1 ring-border"
    >
      <div className={cn("h-1", kind === "cancelled" ? "bg-destructive" : googleFill)} />
      <div className="flex flex-col gap-4 p-3.5">
        <EventHeader event={event} kind={kind} headingId={headingId} />
        {conference !== null && kind !== "cancelled" ? <JoinButton url={conference} /> : null}
        <LocationRow location={event.location} conference={conference} />
        <CalendarEventGuests event={event} />
        <DescriptionRow description={event.description} />
      </div>
    </section>
  );
}
