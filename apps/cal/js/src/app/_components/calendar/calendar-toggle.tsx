import { useId } from "react";
import { toast } from "sonner";

import { sheetRowClass } from "@/app/_components/calendar/sheet-row";
import { ListRow } from "@/components/list-section";
import { Checkbox } from "@/components/ui/checkbox";
import { eventColorStyle } from "@/lib/calendar-colors";
import { errorMessage } from "@/lib/errors";
import { useUpdateCalendar } from "@/lib/queries/calendars";
import type { Calendar } from "@/lib/types/api";

export function CalendarToggle({ calendar }: { calendar: Calendar }) {
  const updateCalendar = useUpdateCalendar();
  const checkId = useId();

  return (
    <ListRow className="p-0 not-first:before:left-12">
      <label htmlFor={checkId} className={sheetRowClass}>
        <span className="flex w-7 shrink-0 justify-center">
          <Checkbox
            id={checkId}
            style={eventColorStyle(calendar.color)}
            className="size-5 rounded-full border-2 border-event data-checked:border-event data-checked:bg-event data-checked:text-event-foreground dark:data-checked:bg-event"
            checked={calendar.visible}
            onCheckedChange={(checked) => {
              updateCalendar.mutate(
                {
                  params: { path: { calendarId: calendar.id } },
                  body: { visible: checked === true },
                },
                {
                  onError: (error) => {
                    toast.error("Couldn’t update calendar", { description: errorMessage(error) });
                  },
                },
              );
            }}
          />
        </span>
        <span className="min-w-0 flex-1 truncate type-body">{calendar.name}</span>
      </label>
    </ListRow>
  );
}
