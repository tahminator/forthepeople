import { BellOffIcon } from "lucide-react";

import { NotificationsSection } from "@/app/settings/_components/notifications-section";
import { DetailPanel } from "@/components/detail-panel";
import { EmptyState } from "@/components/empty-state";
import { DetailListSkeleton } from "@/components/skeletons";
import { usePushStatus } from "@/lib/hooks/use-push-status";

function NotificationsContent() {
  const status = usePushStatus();

  if (status === null) {
    return <DetailListSkeleton />;
  }

  if (status === "disabled") {
    return (
      <EmptyState
        icon={<BellOffIcon />}
        title="Notifications unavailable"
        description="Push notifications aren’t configured on this server."
      />
    );
  }

  return <NotificationsSection />;
}

export function NotificationsPage() {
  return (
    <DetailPanel title="Notifications" backLabel="Settings" backTo="/settings">
      <NotificationsContent />
    </DetailPanel>
  );
}
