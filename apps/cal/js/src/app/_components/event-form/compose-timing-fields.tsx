import { ClockIcon, GlobeIcon, RepeatIcon } from "lucide-react";
import { useId } from "react";

import { ListSection } from "@forthepeople/ui/components/list-section";
import { SelectItem } from "@forthepeople/ui/components/ui/select";
import { Switch } from "@forthepeople/ui/components/ui/switch";

import { DateTimeRow } from "@/app/_components/event-form/date-time-row";
import { FormRow } from "@/app/_components/event-form/form-row";
import { InlineSelect } from "@/app/_components/event-form/inline-select";
import { recurrenceOptions, shiftEndWithStart, withAllDay } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";

const noRepeat = "none";

export function ComposeTimingFields({
  form,
  zones,
  withRange = true,
  onChange,
}: {
  form: DraftFormState;
  zones: string[];
  withRange?: boolean;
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
            onChange(withAllDay(form, checked));
          }}
        />
      </FormRow>
      {withRange ? (
        <>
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
        </>
      ) : null}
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
