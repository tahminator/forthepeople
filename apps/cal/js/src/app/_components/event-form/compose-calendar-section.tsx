import { CalendarIcon } from "lucide-react";
import { useId } from "react";

import { ListSection } from "@forthepeople/ui/components/list-section";
import { SelectItem } from "@forthepeople/ui/components/ui/select";

import type { SectionProps } from "@/app/_components/event-form/compose-text-sections";
import { FormRow } from "@/app/_components/event-form/form-row";
import { InlineSelect } from "@/app/_components/event-form/inline-select";
import { CalendarDot } from "@/components/calendar-dot";
import type { Calendar } from "@/lib/types/api";

export function ComposeCalendarSection({
  form,
  writable,
  onChange,
}: SectionProps & { writable: Calendar[] }) {
  const id = useId();
  const current = writable.find((cal) => cal.id === form.calendarId);

  return (
    <ListSection>
      <FormRow
        icon={current === undefined ? <CalendarIcon /> : <CalendarDot color={current.color} />}
        label="Calendar"
        htmlFor={id}
      >
        <InlineSelect
          id={id}
          name="calendarId"
          value={form.calendarId}
          onValueChange={(calendarId) => {
            onChange({ ...form, calendarId });
          }}
        >
          {writable.map((cal) => (
            <SelectItem key={cal.id} value={cal.id}>
              {cal.name}
            </SelectItem>
          ))}
        </InlineSelect>
      </FormRow>
    </ListSection>
  );
}
