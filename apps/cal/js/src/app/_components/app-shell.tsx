import { UNSAFE_LocationContext } from "react-router";

import { ReconnectBanner } from "@/app/_components/reconnect-banner";
import { TabBar } from "@/app/_components/tab-bar";
import { Toolbar } from "@/app/_components/toolbar";
import { PullIndicator } from "@/components/pull-indicator";
import { useAppSync } from "@/lib/hooks/use-app-sync";
import { useBackgroundOutlet } from "@/lib/hooks/use-background-outlet";
import { useMe } from "@/lib/queries/me";
import { TAB_BAR_CLEARANCE } from "@/lib/tab-bar";

const LocationProvider = UNSAFE_LocationContext.Provider;

function isOverlay(pathname: string): boolean {
  return (
    pathname === "/settings" ||
    pathname.startsWith("/settings/") ||
    pathname.startsWith("/events/") ||
    pathname === "/search" ||
    pathname.startsWith("/compose/") ||
    pathname === "/drafts"
  );
}

export function AppShell() {
  const me = useMe();
  const { pullRef, pull, syncing, triggerSync, reauthAccount } = useAppSync(
    me.data?.id,
    me.data?.termsAccepted === true,
  );
  const { background, overlay } = useBackgroundOutlet(isOverlay);

  return (
    <div className="flex min-h-dvh flex-col">
      <Toolbar onRefresh={triggerSync} refreshing={syncing} />
      <main
        ref={pullRef}
        className={`relative mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 ${TAB_BAR_CLEARANCE}`}
        style={{
          transform: pull.distance > 0 ? `translateY(${pull.distance}px)` : undefined,
          transition: pull.settling && !pull.reducedMotion ? "transform 200ms ease" : undefined,
        }}
      >
        <PullIndicator progress={pull.progress} refreshing={pull.phase === "refreshing"} />
        {reauthAccount === undefined ? null : <ReconnectBanner account={reauthAccount} />}
        {background === null ? null : (
          <LocationProvider value={background.context}>{background.outlet}</LocationProvider>
        )}
      </main>
      <TabBar />
      {overlay}
    </div>
  );
}
