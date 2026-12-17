import { toast } from "sonner";

import { FormError } from "@forthepeople/ui/components/form-error";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formText } from "@forthepeople/ui/lib/form-data";

import { readMailboxColor } from "@/app/settings/mailboxes/_components/mailbox-color-picker";
import { MailboxSettingsFields } from "@/app/settings/mailboxes/_components/mailbox-settings-fields";
import { useComposeTexts } from "@/lib/hooks/use-compose-texts";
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
  const { setSignature, setGreeting } = useComposeTexts();

  return (
    <form
      className="flex flex-col gap-6"
      onSubmit={(event) => {
        event.preventDefault();

        const formData = new FormData(event.currentTarget);
        const signature = formText(formData, "signature");
        const greeting = formText(formData, "greeting");

        update.mutate(
          {
            params: { path: { mailboxId: mailbox.id } },
            body: readBody(formData, mailbox),
          },
          {
            onSuccess: () => {
              setSignature(mailbox.id, signature);
              setGreeting(mailbox.id, greeting);
              toast.success("Mailbox saved");
            },
          },
        );
      }}
    >
      <MailboxSettingsFields mailbox={mailbox} />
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
