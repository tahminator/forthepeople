import { useLocation } from "react-router";

import { AppShell as SharedAppShell } from "@forthepeople/ui/components/app-shell";
import { ShellToolbar } from "@forthepeople/ui/components/shell-toolbar";

import { AddToPlaylistProvider } from "@/app/_components/music/add-to-playlist";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { PlayerLayer } from "@/app/_components/player/player-layer";
import { TabBar } from "@/app/_components/tab-bar";
import { tabTitles } from "@/lib/back-label";
import { useRefreshMusic } from "@/lib/queries/refresh";

const tabPaths = new Set(["/", "/search", "/library"]);

function isOverlay(pathname: string): boolean {
  return !tabPaths.has(pathname);
}

function miniPlayerPlace(pathname: string) {
  if (/^\/settings(?:\/|$)/u.test(pathname)) {
    return "hidden";
  }

  return isOverlay(pathname) ? "atBottom" : "aboveTabs";
}

export function AppShell() {
  const { pathname } = useLocation();
  const refresh = useRefreshMusic();

  return (
    <AddToPlaylistProvider>
      <PlayerLayer mini={miniPlayerPlace(pathname)}>
        <SharedAppShell
          isOverlay={isOverlay}
          tabTitles={tabTitles}
          toolbar={<ShellToolbar />}
          banner={<MiniPlayerSpace />}
          tabBar={<TabBar />}
          onRefresh={refresh}
        />
      </PlayerLayer>
    </AddToPlaylistProvider>
  );
}
