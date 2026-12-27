import { AppShell as SharedAppShell } from "@forthepeople/ui/components/app-shell";
import { ShellToolbar } from "@forthepeople/ui/components/shell-toolbar";

import { tabTitles } from "@/lib/back-label";
import { useRefreshCredentials } from "@/lib/queries/credentials";

function isOverlay(pathname: string): boolean {
  return pathname === "/settings" || pathname.startsWith("/settings/");
}

export function AppShell() {
  const refresh = useRefreshCredentials();

  return (
    <SharedAppShell
      isOverlay={isOverlay}
      tabTitles={tabTitles}
      toolbar={<ShellToolbar />}
      onRefresh={refresh}
    />
  );
}
