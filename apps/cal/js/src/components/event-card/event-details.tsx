import {
  AlignLeftIcon,
  CalendarIcon,
  ExternalLinkIcon,
  MapPinIcon,
  RepeatIcon,
  VideoIcon,
} from "lucide-react";
import type { ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { descriptionPreview, mapsHref, safeHttpUrl } from "@/components/event-card/event-format";
import { EventGuests } from "@/components/event-card/event-guests";
import { eventColorStyle } from "@/lib/calendar-colors";
import { eventWhenLabel } from "@/lib/calendar-format";
import { eventKind } from "@/lib/event-status";
import type { EventKind } from "@/lib/event-status";
import type { CalendarSummary, Event } from "@/lib/types/calendar";

interface EventDetailsProps {
  event: Event;
  calendar?: CalendarSummary | undefined;
  accountEmail?: string | undefined;
  actions?: ReactNode;
  travel?: ReactNode;
}

const kindLabels: Record<EventKind, string> = {
  cancelled: "Cancelled",
  invitation: "Invitation",
  going: "Going",
  maybe: "Maybe",
  declined: "Declined",
  event: "",
};

export function EventDetailRow({ icon, children }: { icon: ReactNode; children: ReactNode }) {
  return (
    <div className="flex gap-5 [&>svg]:size-6 [&>svg]:shrink-0 [&>svg]:text-muted-foreground">
      {icon}
      <div className="min-w-0 flex-1 pt-px">{children}</div>
    </div>
  );
}

function Heading({ event, kind }: { event: Event; kind: EventKind }) {
  const struck = kind === "cancelled" || kind === "declined";

  return (
    <div className="flex gap-5">
      <span className="flex size-6 shrink-0 items-center justify-center pt-1.5">
        <span
          aria-hidden="true"
          className={cn(
            "size-4.5 rounded-[5px]",
            kind === "cancelled" ? "bg-destructive" : "bg-event",
          )}
        />
      </span>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <h1
          className={cn(
            "type-title2 font-semibold break-words",
            struck && "line-through decoration-1",
          )}
        >
          {event.summary === "" ? "Untitled event" : event.summary}
        </h1>
        <span className="type-subheadline text-muted-foreground">{eventWhenLabel(event)}</span>
        {event.isRecurring ? (
          <span className="flex items-center gap-1.5 type-subheadline text-muted-foreground">
            <RepeatIcon aria-hidden="true" className="size-4 shrink-0" />
            {event.recurrence === "" ? "Repeats" : event.recurrence}
          </span>
        ) : null}
        {kindLabels[kind] === "" ? null : (
          <span className="mt-1 self-start rounded-full event-tint px-2.5 py-0.5 type-caption1 font-medium">
            {kindLabels[kind]}
          </span>
        )}
      </div>
    </div>
  );
}

function LocationRow({ location, conference }: { location: string; conference: URL | null }) {
  const url = safeHttpUrl(location);

  if (location === "" || (url !== null && url.href === conference?.href)) {
    return null;
  }

  return (
    <EventDetailRow icon={<MapPinIcon aria-hidden="true" />}>
      <a
        href={url === null ? mapsHref(location) : url.href}
        target="_blank"
        rel="noopener noreferrer"
        className="type-body break-words text-foreground"
      >
        {location}
      </a>
    </EventDetailRow>
  );
}

function DescriptionRow({ description }: { description: string }) {
  const text = descriptionPreview(description);

  if (text === "") {
    return null;
  }

  return (
    <EventDetailRow icon={<AlignLeftIcon aria-hidden="true" />}>
      <p className="type-body break-words whitespace-pre-line">{text}</p>
    </EventDetailRow>
  );
}

export function EventDetails({
  event,
  calendar,
  accountEmail,
  actions,
  travel,
}: EventDetailsProps) {
  const kind = eventKind(event);
  const conference = safeHttpUrl(event.conferenceUrl);
  const external = safeHttpUrl(event.htmlLink);

  return (
    <article
      style={eventColorStyle(calendar?.color)}
      className="flex flex-col gap-6 overflow-hidden rounded-[26px] bg-card px-4 pb-5"
    >
      <div aria-hidden="true" className="-mx-4 -mb-1 h-1 bg-event" />
      <Heading event={event} kind={kind} />
      {conference === null || kind === "cancelled" ? null : (
        <EventDetailRow icon={<VideoIcon aria-hidden="true" />}>
          <Button asChild className="-mt-1.5 rounded-full bg-event text-event-foreground">
            <a href={conference.href} target="_blank" rel="noopener noreferrer">
              {conference.hostname === "meet.google.com" ? "Join with Google Meet" : "Join meeting"}
            </a>
          </Button>
        </EventDetailRow>
      )}
      <LocationRow location={event.location} conference={conference} />
      {travel}
      <EventGuests event={event} spacious />
      {actions === undefined || actions === null ? null : <div className="pl-11">{actions}</div>}
      <DescriptionRow description={event.description} />
      {calendar === undefined && accountEmail === undefined ? null : (
        <EventDetailRow icon={<CalendarIcon aria-hidden="true" />}>
          <div className="flex flex-col">
            <span className="type-body">{calendar?.name ?? "Calendar"}</span>
            {accountEmail === undefined ? null : (
              <span className="type-footnote text-muted-foreground">{accountEmail}</span>
            )}
          </div>
        </EventDetailRow>
      )}
      {external === null ? null : (
        <EventDetailRow icon={<ExternalLinkIcon aria-hidden="true" />}>
          <a
            href={external.href}
            target="_blank"
            rel="noopener noreferrer"
            className="type-body text-primary"
          >
            Open in Google Calendar
          </a>
        </EventDetailRow>
      )}
    </article>
  );
}
