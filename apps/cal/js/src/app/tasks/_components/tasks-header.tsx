import { useState } from "react";

import { CalendarsSheet } from "@/app/_components/calendar/calendars-sheet";
import { ScopeButton } from "@/app/_components/calendar/scope-button";
import type { useCalendarState } from "@/lib/hooks/use-calendar-state";

export function TasksHeader({ cal }: { cal: ReturnType<typeof useCalendarState> }) {
  const [open, setOpen] = useState(false);

  return (
    <header className="flex min-w-0 flex-col items-start px-1">
      <h1 className="type-large-title font-bold">Tasks</h1>
      {cal.accounts.length === 0 ? null : (
        <ScopeButton
          label={cal.scope.accountId === undefined ? "All accounts" : cal.scope.label}
          color={cal.selectedAccount?.color}
          onClick={() => {
            setOpen(true);
          }}
        />
      )}
      <CalendarsSheet open={open} onOpenChange={setOpen} cal={cal} />
    </header>
  );
}
