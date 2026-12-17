import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react";
import { useState } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { formatDayOfMonth, formatWeekday } from "@/lib/calendar-format";
import {
  addMonths,
  formatDateParam,
  isSameDay,
  isSameMonth,
  monthGrid,
  startOfMonth,
  weekStartDay,
} from "@/lib/calendar-time";

const monthLabel = new Intl.DateTimeFormat(undefined, { month: "long", year: "numeric" });

interface MonthPickerProps {
  date: Date;
  today: Date;
  onPick: (day: Date) => void;
}

export function MonthPicker({ date, today, onPick }: MonthPickerProps) {
  const [shown, setShown] = useState(() => startOfMonth(date));
  const weeks = monthGrid(shown, weekStartDay());
  const header = weeks[0] ?? [];

  return (
    <div className="w-full animate-in rounded-[26px] bg-card px-3 pt-2 pb-3 duration-150 fade-in-0 slide-in-from-top-2 motion-reduce:animate-none">
      <div className="flex items-center justify-between pb-1">
        <span className="pl-2 type-subheadline font-semibold">{monthLabel.format(shown)}</span>
        <div className="flex items-center">
          <Button
            variant="ghost"
            size="icon"
            aria-label="Previous month"
            onClick={() => {
              setShown((prev) => addMonths(prev, -1));
            }}
          >
            <ChevronLeftIcon />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            aria-label="Next month"
            onClick={() => {
              setShown((prev) => addMonths(prev, 1));
            }}
          >
            <ChevronRightIcon />
          </Button>
        </div>
      </div>
      <div className="grid grid-cols-7 text-center">
        {header.map((day) => (
          <span key={day.getDay()} className="py-1 type-caption2 text-muted-foreground">
            {formatWeekday(day, "narrow")}
          </span>
        ))}
        {weeks.flat().map((day) => {
          const isToday = isSameDay(day, today);
          const selected = isSameDay(day, date);

          return (
            <button
              key={formatDateParam(day)}
              type="button"
              aria-label={day.toDateString()}
              aria-pressed={selected}
              onClick={() => {
                onPick(day);
              }}
              className="flex justify-center py-0.5 outline-none"
            >
              <span
                className={cn(
                  "flex size-8 items-center justify-center rounded-full type-footnote tabular-nums",
                  isSameMonth(day, shown) ? "text-foreground" : "text-muted-foreground/60",
                  isToday && !selected && "font-semibold text-primary",
                  selected && "bg-primary font-semibold text-primary-foreground",
                )}
              >
                {formatDayOfMonth(day)}
              </span>
            </button>
          );
        })}
      </div>
    </div>
  );
}
