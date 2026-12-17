import { FormError } from "@forthepeople/ui/components/form-error";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formSecret, formText } from "@forthepeople/ui/lib/form-data";

import { AddressRow } from "@/app/settings/mailboxes/_components/address-row";
import { AdvancedSettings } from "@/app/settings/mailboxes/_components/advanced-settings";
import { readServerFields } from "@/app/settings/mailboxes/_components/server-fields";
import { useAddImapMailbox } from "@/lib/queries/mailboxes";
import type { AddImapMailboxBody, Mailbox, MailboxDiscovery } from "@/lib/types/api";

interface ImapStepProps {
  email: string;
  discovery: MailboxDiscovery;
  onReset: () => void;
  onAdded: (mailbox: Mailbox) => void;
}

function passwordHint(providerName: string | null): string {
  return providerName === null
    ? "Use an app password if your provider offers one."
    : `Use an app password if ${providerName} offers one.`;
}

function readBody(form: FormData, email: string): AddImapMailboxBody {
  const username = formText(form, "username");

  return {
    email,
    password: formSecret(form, "password"),
    ...(username.length > 0 ? { username } : {}),
    imap: readServerFields(form, "imap"),
    smtp: readServerFields(form, "smtp"),
  };
}

export function ImapStep({ email, discovery, onReset, onAdded }: ImapStepProps) {
  const add = useAddImapMailbox();

  return (
    <form
      className="flex flex-col gap-6"
      onSubmit={(event) => {
        event.preventDefault();

        add.mutate(
          { body: readBody(new FormData(event.currentTarget), email) },
          { onSuccess: onAdded },
        );
      }}
    >
      <AddressRow email={email} provider={discovery.providerName ?? "IMAP and SMTP"} />
      <TextField
        label="Password"
        name="password"
        type="password"
        autoComplete="current-password"
        required
        hint={passwordHint(discovery.providerName)}
      />
      <AdvancedSettings discovery={discovery} />
      {add.isError ? <FormError title="Couldn’t add this mailbox" error={add.error} /> : null}
      <div className="flex flex-col gap-2">
        <Button type="submit" size="lg" className="w-full" disabled={add.isPending}>
          {add.isPending ? <Spinner /> : null}
          Add mailbox
        </Button>
        <Button type="button" variant="ghost" size="lg" className="w-full" onClick={onReset}>
          Use a different address
        </Button>
      </div>
    </form>
  );
}
