import { NotificationsPage as SharedNotificationsPage } from "@forthepeople/platform/components/settings/notifications-page";

export function NotificationsPage() {
  return (
    <SharedNotificationsPage
      pushTitle="Notify me when I go over a budget"
      footer="Get a notification when spending goes over a budget."
    />
  );
}
