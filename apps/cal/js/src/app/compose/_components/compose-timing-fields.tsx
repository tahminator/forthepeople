import { ListRow, ListSection } from "@/components/list-section";
import { SelectField } from "@/components/select-field";
import { TextField } from "@/components/text-field";
import { SelectItem } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { recurrenceOptions } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";

export function ComposeTimingFields({
  form,
  zones,
  onChange,
}: {
  form: DraftFormState;
  zones: string[];
  onChange: (next: DraftFormState) => void;
}) {
  const inputType = form.allDay ? "date" : "datetime-local";

  return (
    <ListSection header="When">
      <ListRow className="justify-between py-2.5">
        <span className="type-body">All day</span>
        <Switch
          checked={form.allDay}
          aria-label="All day"
          onCheckedChange={(checked) => {
            onChange({ ...form, allDay: checked });
          }}
        />
      </ListRow>
      <div className="px-4 py-2.5">
        <TextField
          label="Start"
          name="start"
          type={inputType}
          value={form.startValue}
          onChange={(event) => {
            onChange({ ...form, startValue: event.target.value });
          }}
        />
      </div>
      <div className="px-4 py-2.5">
        <TextField
          label="End"
          name="end"
          type={inputType}
          value={form.endValue}
          onChange={(event) => {
            onChange({ ...form, endValue: event.target.value });
          }}
        />
      </div>
      <div className="px-4 py-3">
        <SelectField
          label="Time zone"
          name="timeZone"
          defaultValue={form.timeZone}
          onValueChange={(timeZone) => {
            onChange({ ...form, timeZone });
          }}
        >
          {zones.map((zone) => (
            <SelectItem key={zone} value={zone}>
              {zone}
            </SelectItem>
          ))}
        </SelectField>
      </div>
      <div className="px-4 py-3">
        <SelectField
          label="Repeat"
          name="recurrenceRule"
          defaultValue={form.recurrenceRule}
          onValueChange={(recurrenceRule) => {
            onChange({ ...form, recurrenceRule });
          }}
        >
          {recurrenceOptions.map((option) => (
            <SelectItem key={option.value || "none"} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectField>
      </div>
    </ListSection>
  );
}
