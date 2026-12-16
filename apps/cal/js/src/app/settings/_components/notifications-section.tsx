import {
  AccountNotificationSwitches,
  RemindersRow,
} from "@/app/settings/_components/account-notification-rows";
import { PreviewsRow } from "@/app/settings/_components/previews-row";
import { PushSwitchRow, SendTestRow, UnavailableRow } from "@/app/settings/_components/push-rows";
import { ListSection } from "@/components/list-section";
import { usePushStatus } from "@/lib/hooks/use-push-status";
import type { PushStatus } from "@/lib/hooks/use-push-status";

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
    </>
  );
}

export function NotificationsSection() {
  const status = usePushStatus();

  if (status === null || status === "disabled") {
    return null;
  }

  return (
    <div className="flex flex-col gap-6">
      <ListSection
        header="Notifications"
        footer="Turn off previews to hide event titles and organizers on your lock screen."
      >
        <NotificationRows status={status} />
        <RemindersRow />
      </ListSection>
      <AccountNotificationSwitches />
    </div>
  );
}
