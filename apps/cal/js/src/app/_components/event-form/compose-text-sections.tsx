import { AlignLeftIcon, MapPinIcon, VideoIcon } from "lucide-react";
import { useId } from "react";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Switch } from "@forthepeople/ui/components/ui/switch";

import { FormRow } from "@/app/_components/event-form/form-row";
import { AddressField } from "@/components/address-field";
import type { DraftFormState } from "@/lib/draft-fields";
import { useTravelSettings } from "@/lib/queries/travel";

export interface SectionProps {
  form: DraftFormState;
  onChange: (next: DraftFormState) => void;
}

function LocationRows({ form, onChange }: SectionProps) {
  const meetId = useId();
  const suggest = useTravelSettings().data?.enabled === true;

  return (
    <>
      <ListRow className="min-h-12 py-1.5 not-first:before:left-12">
        <AddressField
          label="Location"
          name="location"
          placeholder="Location"
          value={form.location}
          suggest={suggest}
          withRecents
          leading={
            <MapPinIcon aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />
          }
          onChange={(location) => {
            onChange({ ...form, location });
          }}
        />
      </ListRow>
      <FormRow icon={<VideoIcon />} label="Google Meet" htmlFor={meetId}>
        <Switch
          id={meetId}
          checked={form.addConference}
          onCheckedChange={(addConference) => {
            onChange({ ...form, addConference });
          }}
        />
      </FormRow>
    </>
  );
}

export function TitleSection({
  form,
  onChange,
  withLocation = true,
  placeholder = "Title",
}: SectionProps & { withLocation?: boolean; placeholder?: string }) {
  return (
    <ListSection>
      <ListRow className="py-3">
        <input
          aria-label="Title"
          name="summary"
          placeholder={placeholder}
          value={form.summary}
          onChange={(event) => {
            onChange({ ...form, summary: event.target.value });
          }}
          className="w-full bg-transparent type-title3 font-semibold outline-none placeholder:text-muted-foreground"
        />
      </ListRow>
      {withLocation ? <LocationRows form={form} onChange={onChange} /> : null}
    </ListSection>
  );
}

export function LocationSection({ form, onChange }: SectionProps) {
  return (
    <ListSection>
      <LocationRows form={form} onChange={onChange} />
    </ListSection>
  );
}

export function NotesSection({ form, onChange }: SectionProps) {
  return (
    <ListSection>
      <ListRow className="items-start py-3 not-first:before:left-12">
        <AlignLeftIcon
          aria-hidden="true"
          className="mt-0.5 size-5 shrink-0 text-muted-foreground"
        />
        <textarea
          aria-label="Notes"
          placeholder="Notes"
          rows={4}
          value={form.description}
          onChange={(event) => {
            onChange({ ...form, description: event.target.value });
          }}
          className="min-w-0 flex-1 resize-none bg-transparent type-body outline-none placeholder:text-muted-foreground"
        />
      </ListRow>
    </ListSection>
  );
}
