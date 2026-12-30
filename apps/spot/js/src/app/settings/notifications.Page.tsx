import { NotificationsPage as SharedNotificationsPage } from "@forthepeople/platform/components/settings/notifications-page";

export function NotificationsPage() {
  return (
    <SharedNotificationsPage
      pushTitle="Notify me when someone starts using spot"
      footer="Each one says how many of Spotify’s five spots are taken."
    />
  );
}
