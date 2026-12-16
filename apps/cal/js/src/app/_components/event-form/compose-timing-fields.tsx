import { ClockIcon, GlobeIcon, RepeatIcon } from "lucide-react";
import { useId } from "react";

import { DateTimeRow } from "@/app/_components/event-form/date-time-row";
import { FormRow } from "@/app/_components/event-form/form-row";
import { InlineSelect } from "@/app/_components/event-form/inline-select";
import { ListSection } from "@/components/list-section";
import { SelectItem } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { recurrenceOptions, shiftEndWithStart } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";

const noRepeat = "none";

export function ComposeTimingFields({
  form,
  zones,
  onChange,
}: {
  form: DraftFormState;
  zones: string[];
  onChange: (next: DraftFormState) => void;
}) {
  const baseId = useId();

  return (
    <ListSection>
      <FormRow icon={<ClockIcon />} label="All day" htmlFor={`${baseId}-allday`}>
        <Switch
          id={`${baseId}-allday`}
          checked={form.allDay}
          onCheckedChange={(checked) => {
            onChange({ ...form, allDay: checked });
          }}
        />
      </FormRow>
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
      {form.allDay ? null : (
        <FormRow icon={<GlobeIcon />} label="Time zone" htmlFor={`${baseId}-zone`}>
          <InlineSelect
            id={`${baseId}-zone`}
            name="timeZone"
            value={form.timeZone}
            onValueChange={(timeZone) => {
              onChange({ ...form, timeZone });
            }}
          >
            {zones.map((zone) => (
              <SelectItem key={zone} value={zone}>
                {zone.replaceAll("_", " ")}
              </SelectItem>
            ))}
          </InlineSelect>
        </FormRow>
      )}
      <FormRow icon={<RepeatIcon />} label="Repeat" htmlFor={`${baseId}-repeat`}>
        <InlineSelect
          id={`${baseId}-repeat`}
          name="recurrenceRule"
          value={form.recurrenceRule === "" ? noRepeat : form.recurrenceRule}
          onValueChange={(value) => {
            onChange({ ...form, recurrenceRule: value === noRepeat ? "" : value });
          }}
        >
          {recurrenceOptions.map((option) => (
            <SelectItem key={option.value || noRepeat} value={option.value || noRepeat}>
              {option.label}
            </SelectItem>
          ))}
        </InlineSelect>
      </FormRow>
    </ListSection>
  );
}
