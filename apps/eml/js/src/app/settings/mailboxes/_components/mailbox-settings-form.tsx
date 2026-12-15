import { toast } from "sonner";

import { DefaultMailboxField } from "@/app/settings/mailboxes/_components/default-mailbox-field";
import {
  MailboxColorField,
  readMailboxColor,
} from "@/app/settings/mailboxes/_components/mailbox-color-picker";
import { MailboxNameFields } from "@/app/settings/mailboxes/_components/mailbox-name-fields";
import { FormError } from "@/components/form-error";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { formText } from "@/lib/form-data";
import { useUpdateMailbox } from "@/lib/queries/mailboxes";
import type { Mailbox, UpdateMailboxBody } from "@/lib/types/api";

function readBody(form: FormData, mailbox: Mailbox): UpdateMailboxBody {
  return {
    displayName: formText(form, "displayName"),
    senderName: formText(form, "senderName"),
    color: readMailboxColor(form, mailbox.color),
    ...(!mailbox.isDefault && form.get("isDefault") === "on" ? { isDefault: true } : {}),
  };
}

export function MailboxSettingsForm({ mailbox }: { mailbox: Mailbox }) {
  const update = useUpdateMailbox();

  return (
    <form
      className="flex flex-col gap-6"
      onSubmit={(event) => {
        event.preventDefault();

        update.mutate(
          {
            params: { path: { mailboxId: mailbox.id } },
            body: readBody(new FormData(event.currentTarget), mailbox),
          },
          {
            onSuccess: () => {
              toast.success("Mailbox saved");
            },
          },
        );
      }}
    >
      <MailboxNameFields mailbox={mailbox} />
      <MailboxColorField defaultValue={mailbox.color} />
      <DefaultMailboxField isDefault={mailbox.isDefault} />
      {update.isError ? (
        <FormError title="Couldn’t save this mailbox" error={update.error} />
      ) : null}
      <Button type="submit" size="lg" className="w-full" disabled={update.isPending}>
        {update.isPending ? <Spinner /> : null}
        Save
      </Button>
    </form>
  );
}
