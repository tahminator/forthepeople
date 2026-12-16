import { UNSAFE_LocationContext, useLocation } from "react-router";

import { NewEventButton } from "@/app/_components/new-event-button";
import { ReconnectBanner } from "@/app/_components/reconnect-banner";
import { Toolbar } from "@/app/_components/toolbar";
import { PullIndicator } from "@/components/pull-indicator";
import { isTimeGridPath } from "@/lib/calendar-views";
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
  const location = useLocation();
  const backgroundPath = background?.context.location.pathname ?? location.pathname;
  const fullBleed = isTimeGridPath(backgroundPath);

  return (
    <div className="flex min-h-dvh flex-col">
      <Toolbar onRefresh={triggerSync} refreshing={syncing} />
      <main
        ref={pullRef}
        className={`relative mx-auto flex w-full flex-1 flex-col ${fullBleed ? "max-w-5xl pb-24" : `max-w-2xl gap-6 px-4 pt-1 ${TAB_BAR_CLEARANCE}`}`}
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
      <NewEventButton />
      {overlay}
    </div>
  );
}
