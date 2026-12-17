import { CheckIcon, ClockIcon, HelpCircleIcon, UsersIcon, XIcon } from "lucide-react";
import type { ReactNode } from "react";
import { useState } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";

import { eventGuests, guestInitial, guestSummary } from "@/components/event-card/event-format";
import type { CardGuest } from "@/components/event-card/event-format";
import type { AttendeeStatus, Event } from "@/lib/types/calendar";

const collapsedCount = 3;

const statusBadges: Record<AttendeeStatus, { icon: ReactNode; className: string; label: string }> =
  {
    accepted: { icon: <CheckIcon strokeWidth={3} />, className: "bg-success", label: "Going" },
    tentative: {
      icon: <HelpCircleIcon strokeWidth={3} />,
      className: "bg-warning",
      label: "Maybe",
    },
    declined: { icon: <XIcon strokeWidth={3} />, className: "bg-destructive", label: "Not going" },
    "needs-action": {
      icon: <ClockIcon strokeWidth={3} />,
      className: "bg-muted-foreground",
      label: "Awaiting reply",
    },
  };

function StatusBadge({ status }: { status: AttendeeStatus | null }) {
  if (status === null) {
    return null;
  }

  const badge = statusBadges[status];

  return (
    <>
      <span
        aria-hidden="true"
        className={`absolute -right-0.5 -bottom-0.5 flex size-3.5 items-center justify-center rounded-full text-card ring-2 ring-card [&_svg]:size-2.5 ${badge.className}`}
      >
        {badge.icon}
      </span>
      <span className="sr-only">{badge.label}</span>
    </>
  );
}

function GuestRow({ guest }: { guest: CardGuest }) {
  const details = [
    guest.name === "" ? "" : guest.email,
    guest.organizer ? "Organizer" : "",
    guest.optional ? "Optional" : "",
  ].filter((part) => part !== "");

  return (
    <li className="flex min-w-0 items-center gap-3">
      <span className="relative flex size-8 shrink-0 items-center justify-center rounded-full bg-secondary type-footnote font-semibold text-muted-foreground">
        <span aria-hidden="true">{guestInitial(guest)}</span>
        <StatusBadge status={guest.status} />
      </span>
      <span className="flex min-w-0 flex-col">
        <span className="truncate type-subheadline">
          {guest.name === "" ? guest.email : guest.name}
        </span>
        {details.length > 0 ? (
          <span className="truncate type-caption1 text-muted-foreground">
            {details.join(" · ")}
          </span>
        ) : null}
        {guest.comment === "" ? null : (
          <span className="line-clamp-2 type-caption1 text-foreground/80">“{guest.comment}”</span>
        )}
      </span>
    </li>
  );
}

export function EventGuests({ event, spacious = false }: { event: Event; spacious?: boolean }) {
  const [expanded, setExpanded] = useState(false);
  const guests = eventGuests(event);

  if (guests.length === 0) {
    return null;
  }

  const visible = expanded ? guests : guests.slice(0, collapsedCount);
  const summary = guestSummary(guests);

  return (
    <div className={spacious ? "flex gap-5" : "flex gap-3"}>
      <UsersIcon
        aria-hidden="true"
        className={
          spacious
            ? "size-6 shrink-0 text-muted-foreground"
            : "mt-0.5 size-5 shrink-0 text-muted-foreground"
        }
      />
      <div className="flex min-w-0 flex-1 flex-col gap-2.5">
        <div className="flex flex-col">
          <span className="type-subheadline font-medium">{summary.total}</span>
          {summary.breakdown === "" ? null : (
            <span className="type-footnote text-muted-foreground">{summary.breakdown}</span>
          )}
        </div>
        <ul className="flex flex-col gap-2.5">
          {visible.map((guest) => (
            <GuestRow key={guest.email === "" ? guest.name : guest.email} guest={guest} />
          ))}
        </ul>
        {guests.length > collapsedCount ? (
          <Button
            variant="link"
            size="xs"
            aria-expanded={expanded}
            className="self-start px-0 type-footnote text-primary"
            onClick={() => {
              setExpanded(!expanded);
            }}
          >
            {expanded ? "Show fewer" : `Show all ${guests.length} guests`}
          </Button>
        ) : null}
      </div>
    </div>
  );
}
