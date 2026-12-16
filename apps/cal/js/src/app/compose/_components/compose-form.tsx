import { ComposeCalendarSection } from "@/app/_components/event-form/compose-calendar-section";
import { ComposeGuestSection } from "@/app/_components/event-form/compose-guest-section";
import { NotesSection, TitleSection } from "@/app/_components/event-form/compose-text-sections";
import { ComposeTimingFields } from "@/app/_components/event-form/compose-timing-fields";
import { ComposeFooter } from "@/app/compose/_components/compose-footer";
import { commonTimeZones } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import type { Calendar, EventDraft } from "@/lib/types/api";

interface ComposeFormProps {
  draft: EventDraft;
  form: DraftFormState;
  calendars: Calendar[];
  deleting: boolean;
  onChange: (next: DraftFormState) => void;
  onDelete: () => void;
}

export function ComposeForm({
  draft,
  form,
  calendars,
  deleting,
  onChange,
  onDelete,
}: ComposeFormProps) {
  const writable = calendars.filter((cal) => cal.writable);
  const zones = commonTimeZones.includes(form.timeZone)
    ? commonTimeZones
    : [form.timeZone, ...commonTimeZones];

  return (
    <div className="flex flex-col gap-5 pb-8">
      <TitleSection form={form} onChange={onChange} />
      <ComposeTimingFields form={form} zones={zones} onChange={onChange} />
      {draft.mode === "new" && writable.length > 0 ? (
        <ComposeCalendarSection form={form} writable={writable} onChange={onChange} />
      ) : null}
      <ComposeGuestSection form={form} onChange={onChange} />
      <NotesSection form={form} onChange={onChange} />
      <ComposeFooter editing={draft.mode === "edit"} deleting={deleting} onDelete={onDelete} />
    </div>
  );
}
