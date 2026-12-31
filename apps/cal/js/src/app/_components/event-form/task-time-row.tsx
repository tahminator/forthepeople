import { ClockIcon, XIcon } from "lucide-react";
import { useId } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { FormRow, inlineInputClass } from "@/app/_components/event-form/form-row";
import { TaskTimeHelp } from "@/components/task-time-help";

const firstTime = "09:00";

interface TaskTimeRowProps {
  time: string;
  onChange: (time: string) => void;
}

export function TaskTimeRow({ time, onChange }: TaskTimeRowProps) {
  const id = useId();

  return (
    <FormRow icon={<ClockIcon />} label="Time" htmlFor={id}>
      <div className="flex shrink-0 items-center gap-1">
        <TaskTimeHelp />
        {time === "" ? (
          <button
            id={id}
            type="button"
            aria-label="Time, none"
            onClick={() => {
              onChange(firstTime);
            }}
            className={cn(inlineInputClass, "px-2.5")}
          >
            None
          </button>
        ) : (
          <>
            <input
              id={id}
              type="time"
              aria-label="Time"
              step={300}
              value={time}
              onChange={(event) => {
                onChange(event.target.value);
              }}
              className={inlineInputClass}
            />
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Clear time"
              className="text-muted-foreground"
              onClick={() => {
                onChange("");
              }}
            >
              <XIcon />
            </Button>
          </>
        )}
      </div>
    </FormRow>
  );
}
