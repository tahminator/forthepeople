import { cn } from "@forthepeople/ui/lib/utils";

import { formatMessageTime } from "@/lib/list-time";
import type { PackageStatus } from "@/lib/types/api";

const shownEvents = 3;

export function PackageEvents({ events, now }: { events: PackageStatus["events"]; now: number }) {
  if (events.length === 0) {
    return null;
  }

  return (
    <ol aria-label="Latest updates" className="flex flex-col gap-2.5">
      {events.slice(0, shownEvents).map((event, index) => (
        <li key={`${event.occurredAt} ${event.description}`} className="flex gap-2.5">
          <span
            aria-hidden="true"
            className={cn(
              "mt-1.5 size-2 shrink-0 rounded-full",
              index === 0 ? "bg-primary" : "bg-fill",
            )}
          />
          <div className="flex min-w-0 flex-col">
            <span className={cn("type-footnote break-words", index === 0 && "font-semibold")}>
              {event.description}
            </span>
            <span className="type-caption1 text-muted-foreground">
              {event.location === "" ? null : `${event.location} · `}
              {formatMessageTime(event.occurredAt, now)}
            </span>
          </div>
        </li>
      ))}
    </ol>
  );
}
