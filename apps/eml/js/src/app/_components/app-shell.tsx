import { UNSAFE_LocationContext } from "react-router";

import { TabBar } from "@/app/_components/tab-bar";
import { Toolbar } from "@/app/_components/toolbar";
import { useAppBadge } from "@/lib/hooks/use-app-badge";
import { useBackgroundOutlet } from "@/lib/hooks/use-background-outlet";
import { useMailCache } from "@/lib/hooks/use-mail-cache";
import { usePushResync } from "@/lib/hooks/use-push-resync";
import { useMe } from "@/lib/queries/me";
import { useUnreadCounts } from "@/lib/queries/threads";
import { TAB_BAR_CLEARANCE } from "@/lib/tab-bar";

const LocationProvider = UNSAFE_LocationContext.Provider;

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

  useMailCache(me.data?.id);
  usePushResync();

  const unread = useUnreadCounts();

  useAppBadge(unread.data?.total);

  const { background, overlay } = useBackgroundOutlet(isOverlay);

  return (
    <div className="flex min-h-dvh flex-col">
      <Toolbar />
      <main
        className={`mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 ${TAB_BAR_CLEARANCE}`}
      >
        {background === null ? null : (
          <LocationProvider value={background.context}>{background.outlet}</LocationProvider>
        )}
      </main>
      <TabBar />
      {overlay}
    </div>
  );
}
