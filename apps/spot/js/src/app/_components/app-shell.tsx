import { useLocation } from "react-router";

import { AppShell as SharedAppShell } from "@forthepeople/ui/components/app-shell";
import { ShellToolbar } from "@forthepeople/ui/components/shell-toolbar";

import { AddToPlaylistProvider } from "@/app/_components/music/add-to-playlist";
import { MiniPlayer, MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { TabBar } from "@/app/_components/tab-bar";
import { tabTitles } from "@/lib/back-label";
import { usePlayerConnection } from "@/lib/hooks/use-player";
import { usePlayerShortcuts } from "@/lib/hooks/use-player-shortcuts";
import { useRefreshMusic } from "@/lib/queries/refresh";

const tabPaths = new Set(["/", "/search", "/library"]);

function isOverlay(pathname: string): boolean {
  return !tabPaths.has(pathname);
}

function hidesMiniPlayer(pathname: string): boolean {
  return /^\/(?:player|settings)(?:\/|$)/u.test(pathname);
}

export function AppShell() {
  const { pathname } = useLocation();
  const refresh = useRefreshMusic();

  usePlayerConnection();
  usePlayerShortcuts();

  return (
    <AddToPlaylistProvider>
      <SharedAppShell
        isOverlay={isOverlay}
        tabTitles={tabTitles}
        toolbar={<ShellToolbar />}
        banner={<MiniPlayerSpace />}
        tabBar={<TabBar />}
        onRefresh={refresh}
      />
      {hidesMiniPlayer(pathname) ? null : <MiniPlayer aboveTabs={!isOverlay(pathname)} />}
    </AddToPlaylistProvider>
  );
}
