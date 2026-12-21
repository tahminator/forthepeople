import { AlignLeftIcon, MapPinIcon, PlaneIcon, RepeatIcon } from "lucide-react";
import type { ReactNode } from "react";

import { cn } from "@forthepeople/ui/lib/utils";

import { descriptionPreview, mapsHref, safeHttpUrl } from "@/components/event-card/event-format";
import { eventWhenLabel } from "@/lib/calendar-format";
import type { EventKind } from "@/lib/event-status";
import { declineSummary } from "@/lib/out-of-office";
import type { Event } from "@/lib/types/calendar";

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

export function Heading({ event, kind }: { event: Event; kind: EventKind }) {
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
        {event.eventType === "outOfOffice" ? (
          <span className="mt-1 self-start rounded-full event-tint px-2.5 py-0.5 type-caption1 font-medium">
            Out of office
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

export function LocationRow({
  location,
  conference,
}: {
  location: string;
  conference: URL | null;
}) {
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

export function DescriptionRow({ description }: { description: string }) {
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

export function OutOfOfficeRow({ event }: { event: Event }) {
  if (event.outOfOffice === undefined) {
    return null;
  }

  const { declineMode, declineMessage } = event.outOfOffice;

  return (
    <EventDetailRow icon={<PlaneIcon aria-hidden="true" />}>
      <div className="flex flex-col gap-0.5">
        <span className="type-body">{declineSummary(declineMode)}</span>
        {declineMode === "declineNone" || declineMessage === "" ? null : (
          <span className="type-subheadline break-words text-muted-foreground">
            “{declineMessage}”
          </span>
        )}
      </div>
    </EventDetailRow>
  );
}
