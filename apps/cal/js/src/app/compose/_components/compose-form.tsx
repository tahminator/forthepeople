import { ComposeFooter } from "@/app/compose/_components/compose-footer";
import { ComposeGuestSection } from "@/app/compose/_components/compose-guest-section";
import { ComposeTimingFields } from "@/app/compose/_components/compose-timing-fields";
import { ListRow, ListSection } from "@/components/list-section";
import { SelectField } from "@/components/select-field";
import { TextField } from "@/components/text-field";
import { SelectItem } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { commonTimeZones } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import type { Calendar, EventDraft } from "@/lib/types/api";

interface ComposeFormProps {
  draft: EventDraft;
  form: DraftFormState;
  calendars: Calendar[];
  saving: boolean;
  autoSaving: boolean;
  deleting: boolean;
  onChange: (next: DraftFormState) => void;
  onSave: () => void;
  onDelete: () => void;
}

function BasicFields({
  form,
  onChange,
}: {
  form: DraftFormState;
  onChange: (next: DraftFormState) => void;
}) {
  return (
    <ListSection>
      <div className="px-4 py-2.5">
        <TextField
          label="Title"
          name="summary"
          placeholder="Add title"
          value={form.summary}
          onChange={(event) => {
            onChange({ ...form, summary: event.target.value });
          }}
        />
      </div>
      <div className="px-4 py-2.5">
        <TextField
          label="Location"
          name="location"
          placeholder="Add location"
          value={form.location}
          onChange={(event) => {
            onChange({ ...form, location: event.target.value });
          }}
        />
      </div>
      <div className="px-4 py-2">
        <textarea
          aria-label="Description"
          placeholder="Add description"
          rows={3}
          value={form.description}
          onChange={(event) => {
            onChange({ ...form, description: event.target.value });
          }}
          className="w-full resize-y bg-transparent type-body outline-none placeholder:text-muted-foreground"
        />
      </div>
    </ListSection>
  );
}

function CalendarMeetSection({
  draft,
  form,
  writable,
  onChange,
}: {
  draft: EventDraft;
  form: DraftFormState;
  writable: Calendar[];
  onChange: (next: DraftFormState) => void;
}) {
  return (
    <ListSection header="Calendar & Meet">
      {draft.mode === "new" && writable.length > 0 ? (
        <div className="px-4 py-3">
          <SelectField
            label="Calendar"
            name="calendarId"
            defaultValue={form.calendarId}
            onValueChange={(calendarId) => {
              onChange({ ...form, calendarId });
            }}
          >
            {writable.map((cal) => (
              <SelectItem key={cal.id} value={cal.id}>
                {cal.name}
              </SelectItem>
            ))}
          </SelectField>
        </div>
      ) : null}
      <ListRow className="justify-between py-2.5">
        <span className="type-body">Add Google Meet</span>
        <Switch
          checked={form.addConference}
          onCheckedChange={(addConference) => {
            onChange({ ...form, addConference });
          }}
        />
      </ListRow>
    </ListSection>
  );
}

export function ComposeForm({
  draft,
  form,
  calendars,
  saving,
  autoSaving,
  deleting,
  onChange,
  onSave,
  onDelete,
}: ComposeFormProps) {
  const writable = calendars.filter((cal) => cal.writable);
  const zones = commonTimeZones.includes(form.timeZone)
    ? commonTimeZones
    : [form.timeZone, ...commonTimeZones];

  return (
    <div className="flex flex-col gap-6 pb-8">
      <BasicFields form={form} onChange={onChange} />
      <ComposeTimingFields form={form} zones={zones} onChange={onChange} />
      <CalendarMeetSection draft={draft} form={form} writable={writable} onChange={onChange} />
      <ComposeGuestSection form={form} onChange={onChange} />
      <ComposeFooter
        saving={saving}
        autoSaving={autoSaving}
        deleting={deleting}
        onSave={onSave}
        onDelete={onDelete}
      />
    </div>
  );
}
