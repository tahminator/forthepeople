import { UNSAFE_LocationContext } from "react-router";

import { TabBar } from "@/app/_components/tab-bar";
import { Toolbar } from "@/app/_components/toolbar";
import { useBackgroundOutlet } from "@/lib/hooks/use-background-outlet";
import { usePushResync } from "@/lib/hooks/use-push-resync";
import { TAB_BAR_CLEARANCE } from "@/lib/tab-bar";
import { cn } from "@/lib/utils";

const LocationProvider = UNSAFE_LocationContext.Provider;

function isOverlay(pathname: string): boolean {
  return pathname === "/settings" || pathname.startsWith("/settings/");
}

export function AppShell() {
  usePushResync();

  const { background, overlay } = useBackgroundOutlet(isOverlay);

  return (
    <div className="flex min-h-dvh flex-col">
      <Toolbar />
      <main
        className={cn(
          "mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1",
          TAB_BAR_CLEARANCE,
        )}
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
