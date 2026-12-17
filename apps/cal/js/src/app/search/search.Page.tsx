import { useId, useState } from "react";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { SearchField } from "@forthepeople/ui/components/search-field";
import type { SearchDirective } from "@forthepeople/ui/components/search-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Switch } from "@forthepeople/ui/components/ui/switch";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { SearchResults } from "@/app/search/_components/search-results";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useEventSearch } from "@/lib/queries/search";

const searchDirectives: readonly SearchDirective[] = [
  { token: "with:", label: "with:", hint: "guest name or email" },
  { token: "calendar:", label: "calendar:", hint: "calendar name" },
  { token: "has:meet", label: "has:meet", hint: "Google Meet or video link" },
  { token: "is:invite", label: "is:invite", hint: "awaiting your RSVP" },
  { token: "is:allday", label: "is:allday", hint: "all-day events" },
  { token: "after:", label: "after:YYYY-MM-DD", hint: "on or after date" },
  { token: "before:", label: "before:YYYY-MM-DD", hint: "on or before date" },
];

export function SearchPage() {
  const backLabel = useBackLabel("Back");
  const cal = useCalendarState();
  const [state, setState] = useState({ query: "", past: false });
  const pastId = useId();
  const { timeZone } = new Intl.DateTimeFormat().resolvedOptions();
  const search = useEventSearch(state.query, {
    account: cal.scope.accountId,
    past: state.past,
    tz: timeZone,
  });

  const active = state.query.trim() !== "" || state.past;

  return (
    <DetailPanel title="Search" backLabel={backLabel} backTo="/">
      <div className="flex flex-col gap-3">
        <SearchField
          committed={state.query}
          onCommit={(query) => {
            setState((prev) => ({ ...prev, query }));
          }}
          label="Search events"
          placeholder="Search title, guest, location, or operator"
          directives={searchDirectives}
        />
        <div className="flex items-center justify-between gap-2 px-1">
          <div className="flex items-center gap-2 type-subheadline text-muted-foreground">
            <Switch
              id={pastId}
              checked={state.past}
              onCheckedChange={(past) => {
                setState((prev) => ({ ...prev, past }));
              }}
            />
            <label htmlFor={pastId}>Include past events</label>
          </div>
          {cal.scope.accountId === undefined ? null : (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                cal.scope.setAccountScope();
              }}
            >
              {cal.scope.label} ×
            </Button>
          )}
        </div>
      </div>

      <SearchResults
        active={active}
        search={search}
        calendarColors={cal.calendarColors}
        onSelectEvent={cal.openEvent}
      />
    </DetailPanel>
  );
}
