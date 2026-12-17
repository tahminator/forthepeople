import { BellOffIcon } from "lucide-react";
import type { ReactNode } from "react";

import { PreviewsRow } from "@forthepeople/platform/components/settings/previews-row";
import { PushSwitchRow, SendTestRow } from "@forthepeople/platform/components/settings/push-rows";
import { UnavailableRow } from "@forthepeople/platform/components/settings/unavailable-row";
import { usePushStatus } from "@forthepeople/platform/lib/hooks/use-push-status";
import type { PushStatus } from "@forthepeople/platform/lib/hooks/use-push-status";
import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { ListSection } from "@forthepeople/ui/components/list-section";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";

interface PreviewsSetting {
  checked: boolean;
  loading: boolean;
  onUpdate: (showPreviews: boolean) => Promise<unknown>;
}

interface NotificationsPageProps {
  pushTitle: string;
  footer?: string;
  previews?: PreviewsSetting | undefined;
  pushRows?: ((on: boolean) => ReactNode) | undefined;
  rows?: ReactNode;
  sections?: ReactNode;
}

function PushRows({
  status,
  pushTitle,
  previews,
  pushRows,
}: Pick<NotificationsPageProps, "pushTitle" | "previews" | "pushRows"> & {
  status: Exclude<PushStatus, "disabled">;
}) {
  if (status === "unsupported" || status === "denied") {
    return <UnavailableRow status={status} />;
  }

  const on = status === "on";

  return (
    <>
      <PushSwitchRow on={on} title={pushTitle} />
      {on ? <SendTestRow /> : null}
      {previews === undefined ? null : (
        <PreviewsRow
          enabled={on}
          checked={previews.checked}
          loading={previews.loading}
          onUpdate={previews.onUpdate}
        />
      )}
      {pushRows?.(on)}
    </>
  );
}

function NotificationsContent({
  pushTitle,
  footer,
  previews,
  pushRows,
  rows,
  sections,
}: NotificationsPageProps) {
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

  return (
    <>
      <ListSection header="Notifications" footer={footer}>
        <PushRows status={status} pushTitle={pushTitle} previews={previews} pushRows={pushRows} />
        {rows}
      </ListSection>
      {sections}
    </>
  );
}

export function NotificationsPage(props: NotificationsPageProps) {
  return (
    <DetailPanel title="Notifications" backLabel="Settings" backTo="/settings">
      <NotificationsContent {...props} />
    </DetailPanel>
  );
}
