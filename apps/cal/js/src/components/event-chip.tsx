import { PlaneIcon, VideoIcon } from "lucide-react";

import { cn } from "@forthepeople/ui/lib/utils";

import { EventContextMenu } from "@/components/event-context-menu";
import { eventColorStyle } from "@/lib/calendar-colors";
import { isDeclined, isInvitation } from "@/lib/event-status";
import type { Event } from "@/lib/types/calendar";

interface EventChipProps {
  event: Event;
  color?: string | undefined;
  timeLabel?: string | undefined;
  compact?: boolean;
  wrap?: boolean;
  narrow?: boolean;
  onClick?: () => void;
  className?: string;
}

export function EventChip({
  event,
  color,
  timeLabel,
  compact = false,
  wrap = false,
  narrow = false,
  onClick,
  className,
}: EventChipProps) {
  const declined = isDeclined(event);
  const invitation = isInvitation(event);
  const away = event.eventType === "outOfOffice";
  const title = event.summary === "" ? "Untitled event" : event.summary;
  const content = (
    <>
      <span aria-hidden="true" className="w-0.75 shrink-0 self-stretch rounded-full bg-event" />
      <span className="flex min-w-0 flex-1 flex-col overflow-hidden">
        <span className={cn("flex gap-1", wrap ? "items-start" : "items-center")}>
          {away && !narrow ? (
            <PlaneIcon aria-hidden="true" className="size-3 shrink-0 self-center text-event" />
          ) : null}
          <span
            className={cn(
              "font-medium",
              wrap ? "break-words" : "truncate",
              compact ? "type-caption2" : "type-caption1",
              declined && "line-through",
            )}
          >
            {title}
          </span>
          {event.conferenceUrl === "" || narrow ? null : (
            <VideoIcon aria-hidden="true" className="size-3 shrink-0 text-muted-foreground" />
          )}
        </span>
        {timeLabel === undefined || timeLabel === "" ? null : (
          <span
            className={cn(
              "type-caption2 text-muted-foreground tabular-nums",
              wrap ? "break-words" : "truncate",
            )}
          >
            {timeLabel}
          </span>
        )}
      </span>
    </>
  );

  const classes = cn(
    "flex w-full min-w-0 items-stretch overflow-hidden rounded-lg event-tint py-0.5 text-left text-foreground transition-opacity active:opacity-80",
    narrow ? "gap-1 px-1" : "gap-1.5 px-1.5",
    invitation && "outline-1 -outline-offset-1 outline-event outline-dashed",
    away && "event-away",
    declined && "opacity-60",
    className,
  );

  if (onClick === undefined) {
    return (
      <div style={eventColorStyle(color)} className={classes}>
        {content}
      </div>
    );
  }

  return (
    <EventContextMenu event={event} onOpen={onClick}>
      <button type="button" style={eventColorStyle(color)} className={classes} onClick={onClick}>
        {content}
      </button>
    </EventContextMenu>
  );
}
