import { useId } from "react";
import { toast } from "sonner";

import { ListRow, ListRowLabel } from "@forthepeople/ui/components/list-section";
import { Label } from "@forthepeople/ui/components/ui/label";
import { Switch } from "@forthepeople/ui/components/ui/switch";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { mailboxRowClassName, MailboxRowLeading } from "@/app/settings/_components/mailbox-rows";
import { MailboxDot } from "@/components/mailbox-dot";
import {
  useNotificationSettings,
  useUpdateMailboxNotifications,
} from "@/lib/queries/notifications";
import type { Mailbox } from "@/lib/types/api";

export function MailboxNotifyRow({ mailbox, enabled }: { mailbox: Mailbox; enabled: boolean }) {
  const id = useId();
  const settings = useNotificationSettings();
  const update = useUpdateMailboxNotifications();
  const entry = settings.data?.mailboxes.find((item) => item.mailboxId === mailbox.id);

  return (
    <ListRow className={mailboxRowClassName}>
      <MailboxRowLeading>
        <MailboxDot color={mailbox.color} />
      </MailboxRowLeading>
      <Label htmlFor={id} className="min-w-0 flex-1 font-normal">
        <ListRowLabel
          title={mailbox.displayName ?? mailbox.email}
          subtitle={mailbox.displayName === null ? undefined : mailbox.email}
        />
      </Label>
      <Switch
        id={id}
        checked={entry?.notify ?? true}
        disabled={!enabled || entry === undefined}
        onCheckedChange={(checked) => {
          update.mutate(
            { params: { path: { mailboxId: mailbox.id } }, body: { notify: checked } },
            {
              onError: (error) => {
                toast.error("Couldn’t update mailbox", { description: errorMessage(error) });
              },
            },
          );
        }}
      />
    </ListRow>
  );
}
