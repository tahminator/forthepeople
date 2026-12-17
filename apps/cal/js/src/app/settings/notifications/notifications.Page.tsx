import { NotificationsPage as SharedNotificationsPage } from "@forthepeople/platform/components/settings/notifications-page";

import {
  AccountNotificationSwitches,
  RemindersRow,
} from "@/app/settings/_components/account-notification-rows";
import { TravelSection } from "@/app/settings/_components/travel-rows";
import {
  useNotificationSettings,
  useUpdateNotificationSettings,
} from "@/lib/queries/notifications";

export function NotificationsPage() {
  const settings = useNotificationSettings();
  const update = useUpdateNotificationSettings();

  return (
    <SharedNotificationsPage
      pushTitle="Notify me of invitations, reminders and when to leave"
      footer="Turn off previews to hide event titles and organizers on your lock screen."
      previews={{
        checked: settings.data?.showPreviews ?? true,
        loading: settings.data === undefined,
        onUpdate: (showPreviews) => update.mutateAsync({ body: { showPreviews } }),
      }}
      rows={<RemindersRow />}
      sections={
        <>
          <TravelSection />
          <AccountNotificationSwitches />
        </>
      }
    />
  );
}
