import { ComposeCalendarSection } from "@/app/compose/_components/compose-calendar-section";
import { ComposeFooter } from "@/app/compose/_components/compose-footer";
import { ComposeGuestSection } from "@/app/compose/_components/compose-guest-section";
import { NotesSection, TitleSection } from "@/app/compose/_components/compose-text-sections";
import { ComposeTimingFields } from "@/app/compose/_components/compose-timing-fields";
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
