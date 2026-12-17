import { usePushResync } from "@forthepeople/platform/lib/hooks/use-push-resync";
import { useQueryCache } from "@forthepeople/platform/lib/hooks/use-query-cache";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { AppShell as SharedAppShell } from "@forthepeople/ui/components/app-shell";
import { useAppBadge } from "@forthepeople/ui/lib/hooks/use-app-badge";

import { Toolbar } from "@/app/_components/toolbar";
import { tabTitles } from "@/lib/back-label";
import { useMailRefresh } from "@/lib/hooks/use-mail-refresh";
import { mailCache } from "@/lib/mail-cache";
import { useUnreadCounts } from "@/lib/queries/threads";

function isOverlay(pathname: string): boolean {
  return (
    pathname === "/settings" ||
    pathname.startsWith("/settings/") ||
    pathname.startsWith("/threads/") ||
    pathname.startsWith("/compose/")
  );
}

export function AppShell() {
  const me = useMe();

  useQueryCache(mailCache, me.data?.id);
  usePushResync();

  const unread = useUnreadCounts();

  useAppBadge(unread.data?.total);

  const refresh = useMailRefresh();

  return (
    <SharedAppShell
      isOverlay={isOverlay}
      tabTitles={tabTitles}
      toolbar={<Toolbar />}
      onRefresh={refresh}
    />
  );
}
