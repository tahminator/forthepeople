import { useId } from "react";
import { toast } from "sonner";

import { mailboxRowClassName, MailboxRowLeading } from "@/app/settings/_components/mailbox-rows";
import { ListRow, ListRowLabel } from "@/components/list-section";
import { MailboxDot } from "@/components/mailbox-dot";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { errorMessage } from "@/lib/errors";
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
