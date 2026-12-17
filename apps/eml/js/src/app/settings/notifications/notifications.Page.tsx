import { NotificationsPage as SharedNotificationsPage } from "@forthepeople/platform/components/settings/notifications-page";

import { MailboxNotifyRow } from "@/app/settings/_components/mailbox-notify-rows";
import { useMailboxes } from "@/lib/queries/mailboxes";
import {
  useNotificationSettings,
  useUpdateNotificationSettings,
} from "@/lib/queries/notifications";

export function NotificationsPage() {
  const settings = useNotificationSettings();
  const update = useUpdateNotificationSettings();
  const mailboxes = useMailboxes();

  return (
    <SharedNotificationsPage
      pushTitle="Notify me of new mail"
      footer="Turn off previews to hide the sender and subject on your lock screen. A mailbox you turn off stays silent on every device."
      previews={{
        checked: settings.data?.showPreviews ?? true,
        loading: settings.data === undefined,
        onUpdate: (showPreviews) => update.mutateAsync({ body: { showPreviews } }),
      }}
      pushRows={(on) =>
        mailboxes.data?.items.map((mailbox) => (
          <MailboxNotifyRow key={mailbox.id} mailbox={mailbox} enabled={on} />
        ))
      }
    />
  );
}
