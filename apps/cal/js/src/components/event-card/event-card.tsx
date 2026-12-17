import { AlignLeftIcon, ExternalLinkIcon, MapPinIcon, VideoIcon } from "lucide-react";
import type { ReactNode } from "react";
import { useId } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";

import { CalendarDot } from "@/components/calendar-dot";
import { descriptionPreview, mapsHref, safeHttpUrl } from "@/components/event-card/event-format";
import { EventGuests } from "@/components/event-card/event-guests";
import { EventHeader } from "@/components/event-card/event-header";
import { eventColorStyle } from "@/lib/calendar-colors";
import { eventKind } from "@/lib/event-status";
import type { CalendarSummary, Event } from "@/lib/types/calendar";

interface EventCardProps {
  event: Event;
  calendar?: CalendarSummary | undefined;
  accountEmail?: string | undefined;
  showExternalLink?: boolean;
  actions?: ReactNode;
  footerAction?: ReactNode;
}

function JoinButton({ url }: { url: URL }) {
  const meet = url.hostname === "meet.google.com";

  return (
    <div className="flex flex-col items-start gap-1">
      <Button asChild className="rounded-full bg-event text-event-foreground hover:opacity-90">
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
        className="line-clamp-2 type-subheadline break-words text-primary"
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

function FooterRow({
  calendar,
  accountEmail,
  htmlLink,
  footerAction,
}: {
  calendar?: CalendarSummary | undefined;
  accountEmail?: string | undefined;
  htmlLink: URL | null;
  footerAction?: ReactNode;
}) {
  if (
    calendar === undefined &&
    accountEmail === undefined &&
    htmlLink === null &&
    footerAction === undefined
  ) {
    return null;
  }

  const label = [calendar?.name ?? "", accountEmail ?? ""]
    .filter((part) => part !== "")
    .join(" · ");

  return (
    <div className="flex flex-wrap items-center justify-between gap-2 border-t border-border/60 pt-3 type-footnote text-muted-foreground">
      {label === "" ? (
        <span />
      ) : (
        <span className="flex min-w-0 items-center gap-2">
          <CalendarDot color={calendar?.color} />
          <span className="truncate">{label}</span>
        </span>
      )}
      {footerAction ??
        (htmlLink === null ? null : (
          <a
            href={htmlLink.href}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex shrink-0 items-center gap-1 text-primary"
          >
            Open in Google Calendar
            <ExternalLinkIcon aria-hidden="true" className="size-3.5" />
          </a>
        ))}
    </div>
  );
}

export function EventCard({
  event,
  calendar,
  accountEmail,
  showExternalLink = true,
  actions,
  footerAction,
}: EventCardProps) {
  const headingId = useId();
  const kind = eventKind(event);
  const conference = safeHttpUrl(event.conferenceUrl);
  const externalLink = showExternalLink ? safeHttpUrl(event.htmlLink) : null;

  return (
    <section
      aria-labelledby={headingId}
      style={eventColorStyle(calendar?.color)}
      className="overflow-hidden rounded-2xl bg-card ring-1 ring-border"
    >
      <div className={kind === "cancelled" ? "h-1 bg-destructive" : "h-1 bg-event"} />
      <div className="flex flex-col gap-4 p-3.5">
        <EventHeader event={event} kind={kind} headingId={headingId} />
        {conference !== null && kind !== "cancelled" ? <JoinButton url={conference} /> : null}
        <LocationRow location={event.location} conference={conference} />
        <EventGuests event={event} />
        {actions === undefined ? null : <div className="pt-0.5">{actions}</div>}
        <DescriptionRow description={event.description} />
        <FooterRow
          calendar={calendar}
          accountEmail={accountEmail}
          htmlLink={externalLink}
          footerAction={footerAction}
        />
      </div>
    </section>
  );
}
