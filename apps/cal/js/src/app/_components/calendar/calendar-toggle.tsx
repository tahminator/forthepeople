import { useId } from "react";
import { toast } from "sonner";

import { ListLabelRow } from "@forthepeople/ui/components/list-section";
import { Checkbox } from "@forthepeople/ui/components/ui/checkbox";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { eventColorStyle } from "@/lib/calendar-colors";
import { useUpdateCalendar } from "@/lib/queries/calendars";
import type { Calendar } from "@/lib/types/api";

export function CalendarToggle({ calendar }: { calendar: Calendar }) {
  const updateCalendar = useUpdateCalendar();
  const checkId = useId();

  return (
    <ListLabelRow
      htmlFor={checkId}
      leading={
        <span className="flex w-7 justify-center">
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
      }
      title={calendar.name}
    />
  );
}
