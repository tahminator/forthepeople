import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Badge } from "@forthepeople/ui/components/ui/badge";
import { cn } from "@forthepeople/ui/lib/utils";

import { EventContextMenu } from "@/components/event-context-menu";
import { eventColorStyle } from "@/lib/calendar-colors";
import { dayHeading, eventTimeLabel } from "@/lib/calendar-format";
import { formatDateParam } from "@/lib/calendar-time";
import type { DayGroup } from "@/lib/calendar-time";
import { isDeclined, isInvitation } from "@/lib/event-status";
import type { Event } from "@/lib/types/calendar";

function eventSubtitle(event: Event): string {
  if (event.location !== "") {
    return event.location;
  }

  if (event.conferenceUrl !== "") {
    return "Google Meet";
  }

  return "";
}

export function ScheduleEventRow({
  event,
  day,
  color,
  onSelect,
}: {
  event: Event;
  day: Date;
  color?: string | undefined;
  onSelect: (event: Event) => void;
}) {
  const time = eventTimeLabel(event, day);
  const subtitle = eventSubtitle(event);
  const declined = isDeclined(event);
  const invitation = isInvitation(event);

  return (
    <ListRow className="p-0 not-first:before:left-4">
      <EventContextMenu
        event={event}
        onOpen={() => {
          onSelect(event);
        }}
      >
        <button
          type="button"
          style={eventColorStyle(color)}
          onClick={() => {
            onSelect(event);
          }}
          className={cn(
            "flex w-full min-w-0 items-center gap-3 px-4 py-2.5 text-left transition-colors active:bg-accent",
            declined && "opacity-60",
          )}
        >
          <span className="flex w-16 shrink-0 flex-col type-footnote tabular-nums">
            <span className="font-medium text-foreground">{time.start}</span>
            {time.end === "" ? null : <span className="text-muted-foreground">{time.end}</span>}
          </span>

          <span aria-hidden="true" className="w-1 shrink-0 self-stretch rounded-full bg-event" />

          <span className="flex min-w-0 flex-1 flex-col">
            <span className={cn("truncate type-body font-medium", declined && "line-through")}>
              {event.summary === "" ? "Untitled event" : event.summary}
            </span>
            {subtitle === "" ? null : (
              <span className="truncate type-subheadline text-muted-foreground">{subtitle}</span>
            )}
          </span>

          {invitation ? (
            <Badge variant="outline" className="shrink-0 border-event/40 text-foreground">
              Invitation
            </Badge>
          ) : null}
        </button>
      </EventContextMenu>
    </ListRow>
  );
}

export function ScheduleDaySection({
  group,
  today,
  calendarColors,
  onSelectEvent,
}: {
  group: DayGroup<Event>;
  today: Date;
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
}) {
  return (
    <ListSection header={dayHeading(group.day, today)}>
      {group.events.length === 0 ? (
        <ListRow>
          <span className="type-subheadline text-muted-foreground">Nothing scheduled</span>
        </ListRow>
      ) : (
        group.events.map((event) => (
          <ScheduleEventRow
            key={`${event.id === "" ? event.externalId : event.id}-${formatDateParam(group.day)}`}
            event={event}
            day={group.day}
            color={calendarColors.get(event.calendarId)}
            onSelect={onSelectEvent}
          />
        ))
      )}
    </ListSection>
  );
}
