import { ReconnectBanner } from "@forthepeople/ui/components/reconnect-banner";

import { useNotifications } from "@/lib/queries/notifications";

export function ReauthBanner() {
  const notifications = useNotifications();

  return (
    <ReconnectBanner
      items={(notifications.data?.items ?? [])
        .flatMap((item) => item.reauth ?? [])
        .map((item) => ({
          key: item.connectionId,
          title: `Reconnect ${item.institutionName}`,
          description: `${item.institutionName} needs you to sign in again to keep syncing.`,
          to: "/connections",
        }))}
    />
  );
}
