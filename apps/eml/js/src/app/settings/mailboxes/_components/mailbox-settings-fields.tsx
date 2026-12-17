import { DefaultMailboxField } from "@/app/settings/mailboxes/_components/default-mailbox-field";
import { MailboxColorField } from "@/app/settings/mailboxes/_components/mailbox-color-picker";
import { MailboxGreetingField } from "@/app/settings/mailboxes/_components/mailbox-greeting-field";
import { MailboxNameFields } from "@/app/settings/mailboxes/_components/mailbox-name-fields";
import { MailboxSignatureField } from "@/app/settings/mailboxes/_components/mailbox-signature-field";
import type { Mailbox } from "@/lib/types/api";

export function MailboxSettingsFields({ mailbox }: { mailbox: Mailbox }) {
  return (
    <>
      <MailboxNameFields mailbox={mailbox} />
      <MailboxGreetingField mailboxId={mailbox.id} />
      <MailboxSignatureField mailboxId={mailbox.id} />
      <MailboxColorField defaultValue={mailbox.color} />
      <DefaultMailboxField isDefault={mailbox.isDefault} />
    </>
  );
}
