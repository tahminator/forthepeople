import { CheckIcon } from "lucide-react";
import { useState } from "react";

import { ListButtonRow, ListSection } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

import { CalendarToggle } from "@/app/_components/calendar/calendar-toggle";
import { accountColorClass } from "@/lib/account-colors";
import type { Account, Calendar } from "@/lib/types/api";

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
      <ListButtonRow
        aria-pressed={selected}
        onClick={onSelect}
        leading={
          <span
            aria-hidden="true"
            className={cn(
              "flex size-7 items-center justify-center rounded-full type-footnote font-semibold text-white",
              accountColorClass[account.color],
            )}
          >
            {accountInitial(name)}
          </span>
        }
        title={<span className="font-medium">{name}</span>}
        subtitle={account.displayName === null ? undefined : account.email}
        trailing={
          <CheckIcon
            aria-hidden="true"
            className={cn("size-4 shrink-0 text-primary", selected ? null : "invisible")}
          />
        }
      />

      {shown.map((cal) => (
        <CalendarToggle key={cal.id} calendar={cal} />
      ))}

      {calendars.length > collapsedCount ? (
        <ListButtonRow
          tone="primary"
          onClick={() => {
            setExpanded((prev) => !prev);
          }}
          leading={<span className="w-7" />}
          title={expanded ? "Show less" : `Show ${calendars.length - collapsedCount} more`}
        />
      ) : null}
    </ListSection>
  );
}
