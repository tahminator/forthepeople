import { useState } from "react";

import { CalendarsSheet } from "@/app/_components/calendar/calendars-sheet";
import { PeriodStepper } from "@/app/_components/calendar/period-stepper";
import { PeriodTitle } from "@/app/_components/calendar/period-title";
import { MonthPicker } from "@/app/_components/month-picker";
import { useQuickCreate } from "@/app/_components/quick-create-provider";
import type { CalendarView } from "@/lib/calendar-views";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useViewShortcuts } from "@/lib/hooks/use-view-shortcuts";

type HeaderPanel = "none" | "picker" | "calendars";

interface CalendarHeaderProps {
  view: CalendarView;
  shortcuts: boolean;
}

export function CalendarHeader({ view, shortcuts }: CalendarHeaderProps) {
  const { date, today, setDate, step } = useFocusedDate();
  const cal = useCalendarState();
  const quick = useQuickCreate();
  const [panel, setPanel] = useState<HeaderPanel>("none");
  const pickerOpen = panel === "picker";
  const stepView = (direction: number) => {
    step(view, direction);
  };

  useViewShortcuts(view, shortcuts && panel === "none", {
    today: () => {
      setDate(null);
    },
    step: stepView,
    compose: cal.canCompose
      ? () => {
          quick.beginOn(date, today);
        }
      : undefined,
    backLabel: cal.backLabel,
  });

  if (cal.accountsLoaded && cal.accounts.length === 0) {
    return null;
  }

  return (
    <div className="flex flex-col gap-3 px-1">
      <header className="flex items-end justify-between gap-2">
        <PeriodTitle
          view={view}
          date={date}
          today={today}
          scopeLabel={cal.scope.label}
          scopeColor={cal.selectedAccount?.color}
          pickerOpen={pickerOpen}
          onTogglePicker={() => {
            setPanel(pickerOpen ? "none" : "picker");
          }}
          onOpenCalendars={() => {
            setPanel("calendars");
          }}
        />
        {view === "schedule" ? null : <PeriodStepper onStep={stepView} />}
      </header>

      {pickerOpen ? (
        <MonthPicker
          date={date}
          today={today}
          onPick={(day) => {
            setDate(day);
            setPanel("none");
          }}
        />
      ) : null}

      <CalendarsSheet
        open={panel === "calendars"}
        onOpenChange={(open) => {
          setPanel(open ? "calendars" : "none");
        }}
        cal={cal}
      />
    </div>
  );
}
