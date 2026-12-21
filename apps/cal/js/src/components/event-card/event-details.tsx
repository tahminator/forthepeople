import { CalendarIcon, ExternalLinkIcon, VideoIcon } from "lucide-react";
import type { ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";

import {
  DescriptionRow,
  EventDetailRow,
  Heading,
  LocationRow,
  OutOfOfficeRow,
} from "@/components/event-card/event-detail-rows";
import { safeHttpUrl } from "@/components/event-card/event-format";
import { EventGuests } from "@/components/event-card/event-guests";
import { eventColorStyle } from "@/lib/calendar-colors";
import { eventKind } from "@/lib/event-status";
import type { CalendarSummary, Event } from "@/lib/types/calendar";

interface EventDetailsProps {
  event: Event;
  calendar?: CalendarSummary | undefined;
  accountEmail?: string | undefined;
  actions?: ReactNode;
  travel?: ReactNode;
}

export function EventDetails({
  event,
  calendar,
  accountEmail,
  actions,
  travel,
}: EventDetailsProps) {
  const away = event.eventType === "outOfOffice";
  const kind = away ? "event" : eventKind(event);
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
      <OutOfOfficeRow event={event} />
      <LocationRow location={event.location} conference={conference} />
      {travel}
      {away ? null : <EventGuests event={event} spacious />}
      {away || actions === undefined || actions === null ? null : (
        <div className="pl-11">{actions}</div>
      )}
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
