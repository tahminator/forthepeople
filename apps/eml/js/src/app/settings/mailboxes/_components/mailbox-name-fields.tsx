import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Input } from "@forthepeople/ui/components/ui/input";

import type { Mailbox } from "@/lib/types/api";

const maxNameLength = 100;

const inlineInputClassName = "h-auto rounded-none bg-transparent px-0 focus-visible:ring-0";

export function MailboxNameFields({ mailbox }: { mailbox: Mailbox }) {
  return (
    <>
      <ListSection header="Display name" footer="Shown in eml instead of the address.">
        <ListRow>
          <Input
            name="displayName"
            defaultValue={mailbox.displayName ?? ""}
            placeholder={mailbox.email}
            aria-label="Display name"
            maxLength={maxNameLength}
            autoComplete="off"
            enterKeyHint="done"
            className={inlineInputClassName}
          />
        </ListRow>
      </ListSection>
      <ListSection header="Sender name" footer="Name recipients see.">
        <ListRow>
          <Input
            name="senderName"
            defaultValue={mailbox.senderName ?? ""}
            placeholder="Your name"
            aria-label="Sender name"
            maxLength={maxNameLength}
            autoComplete="name"
            enterKeyHint="done"
            className={inlineInputClassName}
          />
        </ListRow>
      </ListSection>
    </>
  );
}
