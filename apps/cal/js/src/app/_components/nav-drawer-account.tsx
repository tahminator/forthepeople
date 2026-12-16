import { CheckIcon } from "lucide-react";
import { useId, useState } from "react";
import { toast } from "sonner";

import { Checkbox } from "@/components/ui/checkbox";
import { accountColorClass } from "@/lib/account-colors";
import { eventColorStyle } from "@/lib/calendar-colors";
import { errorMessage } from "@/lib/errors";
import { useUpdateCalendar } from "@/lib/queries/calendars";
import type { Account, Calendar } from "@/lib/types/api";
import { cn } from "@/lib/utils";

const collapsedCount = 3;

interface NavDrawerAccountProps {
  account: Account;
  calendars: Calendar[];
  selected: boolean;
  onSelect: () => void;
}

export function accountInitial(label: string): string {
  return label.trim().charAt(0).toUpperCase() || "?";
}

function CalendarToggle({ calendar }: { calendar: Calendar }) {
  const updateCalendar = useUpdateCalendar();
  const checkId = useId();

  return (
    <label htmlFor={checkId} className="flex min-h-11 items-center gap-3.5 px-4 active:bg-fill">
      <span className="flex w-8 shrink-0 justify-center">
        <Checkbox
          id={checkId}
          style={eventColorStyle(calendar.color)}
          className="size-5 rounded-full border-2 border-event data-checked:border-event data-checked:bg-event data-checked:text-event-foreground dark:data-checked:bg-event"
          checked={calendar.visible}
          onCheckedChange={(checked) => {
            updateCalendar.mutate(
              {
                params: { path: { calendarId: calendar.id } },
                body: { visible: checked === true },
              },
              {
                onError: (error) => {
                  toast.error("Couldn’t update calendar", { description: errorMessage(error) });
                },
              },
            );
          }}
        />
      </span>
      <span className="min-w-0 flex-1 truncate type-body">{calendar.name}</span>
    </label>
  );
}

export function NavDrawerAccount({
  account,
  calendars,
  selected,
  onSelect,
}: NavDrawerAccountProps) {
  const [expanded, setExpanded] = useState(false);
  const shown = expanded ? calendars : calendars.slice(0, collapsedCount);

  return (
    <section className="flex flex-col border-t border-border/40 py-2">
      <button
        type="button"
        aria-pressed={selected}
        onClick={onSelect}
        className="flex min-h-12 items-center gap-3.5 px-4 text-left outline-none active:bg-fill"
      >
        <span
          aria-hidden="true"
          className={cn(
            "flex size-8 shrink-0 items-center justify-center rounded-full type-subheadline font-semibold text-white",
            accountColorClass[account.color],
          )}
        >
          {accountInitial(account.displayName ?? account.email)}
        </span>
        <span className="min-w-0 flex-1 truncate type-subheadline">{account.email}</span>
        {selected ? (
          <CheckIcon aria-hidden="true" className="size-5 shrink-0 text-primary" />
        ) : null}
      </button>

      {shown.map((cal) => (
        <CalendarToggle key={cal.id} calendar={cal} />
      ))}

      {calendars.length > collapsedCount ? (
        <button
          type="button"
          onClick={() => {
            setExpanded((prev) => !prev);
          }}
          className="flex min-h-10 items-center pr-4 pl-15.5 text-left type-subheadline text-primary outline-none active:bg-fill"
        >
          {expanded ? "Show less" : "Show more"}
        </button>
      ) : null}
    </section>
  );
}
