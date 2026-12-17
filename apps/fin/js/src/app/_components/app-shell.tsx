import { usePushResync } from "@forthepeople/platform/lib/hooks/use-push-resync";
import { AppShell as SharedAppShell } from "@forthepeople/ui/components/app-shell";

import { ReauthBanner } from "@/app/_components/reauth-banner";
import { TabBar } from "@/app/_components/tab-bar";
import { Toolbar } from "@/app/_components/toolbar";
import { tabTitles } from "@/lib/back-label";
import { useRefreshAll } from "@/lib/hooks/use-refresh-all";

function isOverlay(pathname: string): boolean {
  return pathname === "/settings" || pathname.startsWith("/settings/");
}

export function AppShell() {
  usePushResync();

  const { refreshing, refresh } = useRefreshAll();

  return (
    <SharedAppShell
      isOverlay={isOverlay}
      tabTitles={tabTitles}
      toolbar={
        <Toolbar
          refreshing={refreshing}
          onRefresh={() => {
            void refresh();
          }}
        />
      }
      banner={<ReauthBanner />}
      tabBar={<TabBar />}
      onRefresh={refresh}
    />
  );
}
