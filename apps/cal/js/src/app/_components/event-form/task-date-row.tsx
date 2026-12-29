import { CalendarIcon, XIcon } from "lucide-react";
import { useId, useState } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { FormRow, inlineInputClass } from "@/app/_components/event-form/form-row";
import { MonthPicker } from "@/app/_components/month-picker";
import { formatDateParam, parseDateParam } from "@/lib/calendar-time";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { taskDueLabel } from "@/lib/tasks";

interface TaskDateRowProps {
  due: string;
  onChange: (due: string) => void;
}

export function TaskDateRow({ due, onChange }: TaskDateRowProps) {
  const id = useId();
  const [open, setOpen] = useState(false);
  const { today } = useFocusedDate();

  return (
    <>
      <FormRow icon={<CalendarIcon />} label="Date" htmlFor={id}>
        <div className="flex shrink-0 items-center gap-1">
          <button
            id={id}
            type="button"
            aria-label={`Date, ${due === "" ? "none" : taskDueLabel(due, today)}`}
            aria-expanded={open}
            onClick={() => {
              setOpen((prev) => !prev);
            }}
            className={cn(inlineInputClass, "px-2.5", open && "text-primary")}
          >
            {due === "" ? "None" : taskDueLabel(due, today)}
          </button>
          {due === "" ? null : (
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Clear date"
              className="text-muted-foreground"
              onClick={() => {
                setOpen(false);
                onChange("");
              }}
            >
              <XIcon />
            </Button>
          )}
        </div>
      </FormRow>
      {open ? (
        <li className="px-1 pb-1">
          <MonthPicker
            date={parseDateParam(due) ?? today}
            today={today}
            onPick={(next) => {
              setOpen(false);
              onChange(formatDateParam(next));
            }}
          />
        </li>
      ) : null}
    </>
  );
}
