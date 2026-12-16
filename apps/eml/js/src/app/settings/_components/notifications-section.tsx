import { MailboxNotifyRow } from "@/app/settings/_components/mailbox-notify-rows";
import { PreviewsRow } from "@/app/settings/_components/previews-row";
import { PushSwitchRow, SendTestRow, UnavailableRow } from "@/app/settings/_components/push-rows";
import { ListSection } from "@/components/list-section";
import { usePushStatus } from "@/lib/hooks/use-push-status";
import type { PushStatus } from "@/lib/hooks/use-push-status";
import { useMailboxes } from "@/lib/queries/mailboxes";

function MailboxNotifyRows({ enabled }: { enabled: boolean }) {
  const mailboxes = useMailboxes();

  return mailboxes.data?.items.map((mailbox) => (
    <MailboxNotifyRow key={mailbox.id} mailbox={mailbox} enabled={enabled} />
  ));
}

function NotificationRows({ status }: { status: Exclude<PushStatus, "disabled"> }) {
  if (status === "unsupported" || status === "denied") {
    return <UnavailableRow status={status} />;
  }

  const on = status === "on";

  return (
    <>
      <PushSwitchRow on={on} />
      {on ? <SendTestRow /> : null}
      <PreviewsRow enabled={on} />
      <MailboxNotifyRows enabled={on} />
    </>
  );
}

export function NotificationsSection() {
  const status = usePushStatus();

  if (status === null || status === "disabled") {
    return null;
  }

  return (
    <ListSection
      header="Notifications"
      footer="Turn off previews to hide the sender and subject on your lock screen. A mailbox you turn off stays silent on every device."
    >
      <NotificationRows status={status} />
    </ListSection>
  );
}
