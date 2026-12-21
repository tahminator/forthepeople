import { CalendarXIcon, MessageSquareTextIcon } from "lucide-react";
import { useId } from "react";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { SelectItem } from "@forthepeople/ui/components/ui/select";

import type { SectionProps } from "@/app/_components/event-form/compose-text-sections";
import { FormRow } from "@/app/_components/event-form/form-row";
import { InlineSelect } from "@/app/_components/event-form/inline-select";
import { declineOptions } from "@/lib/out-of-office";
import type { DeclineMode } from "@/lib/types/api";

const messageLimit = 1000;

export function DeclineModeRow({ form, onChange }: SectionProps) {
  const id = useId();

  return (
    <FormRow icon={<CalendarXIcon />} label="Decline meetings" htmlFor={id}>
      <InlineSelect
        id={id}
        name="declineMode"
        value={form.declineMode}
        onValueChange={(value) => {
          const option = declineOptions.find((item) => item.value === value);

          if (option !== undefined) {
            onChange({ ...form, declineMode: option.value satisfies DeclineMode });
          }
        }}
      >
        {declineOptions.map((option) => (
          <SelectItem key={option.value} value={option.value}>
            {option.label}
          </SelectItem>
        ))}
      </InlineSelect>
    </FormRow>
  );
}

export function DeclineMessageRow({ form, onChange }: SectionProps) {
  if (form.declineMode === "declineNone") {
    return null;
  }

  return (
    <ListRow className="items-start py-3 not-first:before:left-12">
      <MessageSquareTextIcon
        aria-hidden="true"
        className="mt-0.5 size-5 shrink-0 text-muted-foreground"
      />
      <textarea
        aria-label="Decline message"
        placeholder="Message sent with each decline"
        rows={2}
        maxLength={messageLimit}
        value={form.declineMessage}
        onChange={(event) => {
          onChange({ ...form, declineMessage: event.target.value });
        }}
        className="min-w-0 flex-1 resize-none bg-transparent type-body outline-none placeholder:text-muted-foreground"
      />
    </ListRow>
  );
}

export function OutOfOfficeSection({ form, onChange }: SectionProps) {
  return (
    <ListSection>
      <DeclineModeRow form={form} onChange={onChange} />
      <DeclineMessageRow form={form} onChange={onChange} />
    </ListSection>
  );
}

export function DeclineMessageSection({ form, onChange }: SectionProps) {
  if (form.declineMode === "declineNone") {
    return null;
  }

  return (
    <ListSection>
      <DeclineMessageRow form={form} onChange={onChange} />
    </ListSection>
  );
}
