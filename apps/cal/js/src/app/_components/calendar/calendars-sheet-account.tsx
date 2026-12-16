import { CheckIcon } from "lucide-react";
import { useState } from "react";

import { CalendarToggle } from "@/app/_components/calendar/calendar-toggle";
import { sheetRowClass } from "@/app/_components/calendar/sheet-row";
import { ListRow, ListSection } from "@/components/list-section";
import { accountColorClass } from "@/lib/account-colors";
import type { Account, Calendar } from "@/lib/types/api";
import { cn } from "@/lib/utils";

const collapsedCount = 4;

export function accountInitial(label: string): string {
  return label.trim().charAt(0).toUpperCase() || "?";
}

interface CalendarsSheetAccountProps {
  account: Account;
  calendars: Calendar[];
  selected: boolean;
  onSelect: () => void;
}

export function CalendarsSheetAccount({
  account,
  calendars,
  selected,
  onSelect,
}: CalendarsSheetAccountProps) {
  const [expanded, setExpanded] = useState(false);
  const shown = expanded ? calendars : calendars.slice(0, collapsedCount);
  const name = account.displayName ?? account.email;

  return (
    <ListSection>
      <ListRow className="p-0">
        <button type="button" aria-pressed={selected} onClick={onSelect} className={sheetRowClass}>
          <span
            aria-hidden="true"
            className={cn(
              "flex size-7 shrink-0 items-center justify-center rounded-full type-footnote font-semibold text-white",
              accountColorClass[account.color],
            )}
          >
            {accountInitial(name)}
          </span>
          <span className="min-w-0 flex-1">
            <span className="block truncate type-body font-medium">{name}</span>
            {account.displayName === null ? null : (
              <span className="block truncate type-footnote text-muted-foreground">
                {account.email}
              </span>
            )}
          </span>
          <CheckIcon
            aria-hidden="true"
            className={cn("size-4 shrink-0 text-primary", selected ? null : "invisible")}
          />
        </button>
      </ListRow>

      {shown.map((cal) => (
        <CalendarToggle key={cal.id} calendar={cal} />
      ))}

      {calendars.length > collapsedCount ? (
        <ListRow className="p-0 not-first:before:left-12">
          <button
            type="button"
            onClick={() => {
              setExpanded((prev) => !prev);
            }}
            className={cn(sheetRowClass, "pl-14 type-subheadline text-primary")}
          >
            {expanded ? "Show less" : `Show ${calendars.length - collapsedCount} more`}
          </button>
        </ListRow>
      ) : null}
    </ListSection>
  );
}
