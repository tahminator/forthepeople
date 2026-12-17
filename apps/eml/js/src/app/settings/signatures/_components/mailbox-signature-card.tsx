import { useState } from "react";
import { toast } from "sonner";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Input } from "@forthepeople/ui/components/ui/input";

import { MailboxDot } from "@/components/mailbox-dot";
import { greetingPlaceholder } from "@/lib/greetings";
import { mailboxTitle } from "@/lib/mailbox-links";
import type { Mailbox } from "@/lib/types/api";

export interface MailboxComposeTexts {
  greeting: string;
  signature: string;
}

function trimTexts(texts: MailboxComposeTexts): MailboxComposeTexts {
  return { greeting: texts.greeting.trim(), signature: texts.signature.trim() };
}

export function MailboxSignatureCard({
  mailbox,
  saved,
  onSave,
}: {
  mailbox: Mailbox;
  saved: MailboxComposeTexts;
  onSave: (texts: MailboxComposeTexts) => void;
}) {
  const [value, setValue] = useState(saved);
  const title = mailboxTitle(mailbox);
  const dirty =
    value.greeting.trim() !== saved.greeting.trim() ||
    value.signature.trim() !== saved.signature.trim();

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();

        const trimmed = trimTexts(value);

        onSave(trimmed);
        setValue(trimmed);
        toast.success("Saved");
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
          <Input
            name="greeting"
            value={value.greeting}
            placeholder={`Optional greeting, like ${greetingPlaceholder}`}
            aria-label={`Greeting for ${title}`}
            autoComplete="off"
            enterKeyHint="done"
            onChange={(event) => {
              setValue({ ...value, greeting: event.target.value });
            }}
            className="h-auto rounded-none bg-transparent px-0 focus-visible:ring-0"
          />
        </ListRow>
        <ListRow className="not-first:before:left-4">
          <textarea
            name="signature"
            rows={3}
            value={value.signature}
            placeholder="Optional email signature"
            aria-label={`Signature for ${title}`}
            onChange={(event) => {
              setValue({ ...value, signature: event.target.value });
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
