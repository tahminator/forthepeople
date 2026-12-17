import { useId, useState } from "react";

import { cn } from "@forthepeople/ui/lib/utils";

import { FormRow, inlineInputClass } from "@/app/_components/event-form/form-row";
import { MonthPicker } from "@/app/_components/month-picker";
import { formatDateParam } from "@/lib/calendar-time";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";

interface DateTimeRowProps {
  label: string;
  value: string;
  allDay: boolean;
  onChange: (value: string) => void;
}

const dateLabel = new Intl.DateTimeFormat(undefined, {
  month: "short",
  day: "numeric",
  year: "numeric",
});

function splitValue(value: string): { day: string; time: string } {
  const [day = "", time = ""] = value.split("T");

  return { day, time: time.slice(0, 5) };
}

function parseDay(day: string): Date {
  const [year = 0, month = 1, date = 1] = day.split("-").map(Number);

  return new Date(year, month - 1, date);
}

export function DateTimeRow({ label, value, allDay, onChange }: DateTimeRowProps) {
  const id = useId();
  const [open, setOpen] = useState(false);
  const { today } = useFocusedDate();
  const { day, time } = splitValue(value);
  const picked = parseDay(day);

  return (
    <>
      <FormRow label={label} htmlFor={id} className="pl-12">
        <div className="flex shrink-0 items-center gap-1.5">
          <button
            id={id}
            type="button"
            aria-label={`${label} date`}
            aria-expanded={open}
            onClick={() => {
              setOpen((prev) => !prev);
            }}
            className={cn(inlineInputClass, "px-2.5", open && "text-primary")}
          >
            {day === "" ? "Choose" : dateLabel.format(picked)}
          </button>
          {allDay ? null : (
            <input
              type="time"
              aria-label={`${label} time`}
              step={300}
              value={time}
              onChange={(event) => {
                onChange(`${day}T${event.target.value}`);
              }}
              className={inlineInputClass}
            />
          )}
        </div>
      </FormRow>
      {open ? (
        <div className="px-1 pb-1">
          <MonthPicker
            date={picked}
            today={today}
            onPick={(next) => {
              setOpen(false);
              onChange(allDay ? formatDateParam(next) : `${formatDateParam(next)}T${time}`);
            }}
          />
        </div>
      ) : null}
    </>
  );
}
