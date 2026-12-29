import { ChevronDownIcon } from "lucide-react";

import { cn } from "@forthepeople/ui/lib/utils";

import { ScopeButton } from "@/app/_components/calendar/scope-button";
import { periodTitle } from "@/lib/calendar-format";
import type { CalendarView } from "@/lib/calendar-views";
import { viewDays } from "@/lib/calendar-views";
import type { AccountColor } from "@/lib/types/calendar";

interface PeriodTitleProps {
  view: CalendarView;
  date: Date;
  today: Date;
  scopeLabel: string;
  scopeColor: AccountColor | undefined;
  pickerOpen: boolean;
  onTogglePicker: () => void;
  onOpenCalendars: () => void;
}

export function PeriodTitle({
  view,
  date,
  today,
  scopeLabel,
  scopeColor,
  pickerOpen,
  onTogglePicker,
  onOpenCalendars,
}: PeriodTitleProps) {
  const title = periodTitle(view, viewDays(view, date), today);

  return (
    <div className="flex min-w-0 flex-col items-start">
      <button
        type="button"
        aria-expanded={pickerOpen}
        aria-label={`${title}, choose date`}
        onClick={onTogglePicker}
        className="flex max-w-full items-center gap-1.5 rounded-lg text-left outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
      >
        <h1 className="truncate type-large-title font-bold">{title}</h1>
        <ChevronDownIcon
          aria-hidden="true"
          className={cn(
            "mt-1 size-5 shrink-0 text-muted-foreground transition-transform duration-200 motion-reduce:transition-none",
            pickerOpen && "rotate-180",
          )}
        />
      </button>
      <ScopeButton label={scopeLabel} color={scopeColor} onClick={onOpenCalendars} />
    </div>
  );
}
