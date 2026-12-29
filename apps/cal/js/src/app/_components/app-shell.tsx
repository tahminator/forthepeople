import { AppShell as SharedAppShell } from "@forthepeople/ui/components/app-shell";
import { ReconnectBanner } from "@forthepeople/ui/components/reconnect-banner";

import { QuickCreateLayer } from "@/app/_components/calendar/quick-create-layer";
import { ShellHeader } from "@/app/_components/shell-header";
import { TabBar } from "@/app/_components/tab-bar";
import { Toolbar } from "@/app/_components/toolbar";
import { tabTitles } from "@/lib/back-label";
import { isTimeGridPath } from "@/lib/calendar-views";
import { useAppSync } from "@/lib/hooks/use-app-sync";

function isOverlay(pathname: string): boolean {
  return (
    pathname === "/settings" ||
    pathname.startsWith("/settings/") ||
    pathname.startsWith("/events/") ||
    pathname === "/search" ||
    pathname.startsWith("/compose/") ||
    pathname === "/drafts" ||
    pathname.startsWith("/tasks/")
  );
}

export function AppShell() {
  const { syncing, triggerSync, refresh, reauthAccount } = useAppSync();

  return (
    <SharedAppShell
      isOverlay={isOverlay}
      tabTitles={tabTitles}
      isWide={isTimeGridPath}
      toolbar={<Toolbar refreshing={syncing} onRefresh={triggerSync} />}
      banner={
        reauthAccount === undefined ? undefined : (
          <ReconnectBanner
            items={[
              {
                key: reauthAccount.id,
                title: `Reconnect ${reauthAccount.displayName ?? reauthAccount.email}`,
                description:
                  reauthAccount.lastError ?? "Google needs you to sign in again to keep syncing.",
                to: `/settings/accounts/${reauthAccount.id}`,
              },
            ]}
          />
        )
      }
      header={<ShellHeader />}
      tabBar={<TabBar />}
      onRefresh={refresh}
    >
      <QuickCreateLayer />
    </SharedAppShell>
  );
}
