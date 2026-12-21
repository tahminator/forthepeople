import type { SectionProps } from "@/app/_components/event-form/compose-text-sections";
import { DateTimeRow } from "@/app/_components/event-form/date-time-row";
import { shiftEndWithStart } from "@/lib/draft-fields";

export function OutOfOfficeTimes({ form, onChange }: SectionProps) {
  return (
    <ul>
      <DateTimeRow
        label="Starts"
        value={form.startValue}
        allDay={form.allDay}
        onChange={(startValue) => {
          onChange({ ...form, startValue, endValue: shiftEndWithStart(form, startValue) });
        }}
      />
      <DateTimeRow
        label="Ends"
        value={form.endValue}
        allDay={form.allDay}
        onChange={(endValue) => {
          onChange({ ...form, endValue });
        }}
      />
    </ul>
  );
}
