import { useState } from "react";
import { toast } from "sonner";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";

import { MailboxDot } from "@/components/mailbox-dot";
import { mailboxTitle } from "@/lib/mailbox-links";
import type { Mailbox } from "@/lib/types/api";

export function MailboxSignatureCard({
  mailbox,
  saved,
  onSave,
}: {
  mailbox: Mailbox;
  saved: string;
  onSave: (signature: string) => void;
}) {
  const [value, setValue] = useState(saved);
  const title = mailboxTitle(mailbox);
  const dirty = value.trim() !== saved.trim();

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();

        const trimmed = value.trim();

        onSave(trimmed);
        setValue(trimmed);
        toast.success("Signature saved");
      }}
    >
      <ListSection
        header={
          <span className="flex items-center gap-2">
            <MailboxDot color={mailbox.color} />
            <span className="truncate">{title}</span>
            {mailbox.displayName === null ? null : (
              <span className="truncate text-muted-foreground/80 normal-case">{mailbox.email}</span>
            )}
          </span>
        }
      >
        <ListRow>
          <textarea
            name="signature"
            rows={3}
            value={value}
            placeholder="Optional email signature"
            aria-label={`Signature for ${title}`}
            onChange={(event) => {
              setValue(event.target.value);
            }}
            className="min-h-20 w-full resize-y bg-transparent py-1 type-body outline-none placeholder:text-muted-foreground"
          />
        </ListRow>
        <ListRow className="justify-end not-first:before:left-4">
          <Button type="submit" size="sm" disabled={!dirty}>
            Save
          </Button>
        </ListRow>
      </ListSection>
    </form>
  );
}
