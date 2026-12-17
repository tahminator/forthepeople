import type { ReactNode } from "react";
import { UNSAFE_LocationContext, useLocation } from "react-router";

import { PullIndicator } from "@forthepeople/ui/components/pull-indicator";
import { useBackgroundOutlet } from "@forthepeople/ui/lib/hooks/use-background-outlet";
import { usePanelCount } from "@forthepeople/ui/lib/hooks/use-panel-count";
import { usePullToRefresh } from "@forthepeople/ui/lib/hooks/use-pull-to-refresh";
import { ShellContext } from "@forthepeople/ui/lib/shell-context";
import { tabTitle } from "@forthepeople/ui/lib/tab-title";
import { cn } from "@forthepeople/ui/lib/utils";

const LocationProvider = UNSAFE_LocationContext.Provider;

const neverRefresh = () => Promise.resolve();

interface AppShellProps {
  isOverlay: (pathname: string) => boolean;
  isWide?: (pathname: string) => boolean;
  tabTitles: Partial<Record<string, string>>;
  toolbar: ReactNode;
  banner?: ReactNode;
  header?: ReactNode;
  tabBar?: ReactNode;
  onRefresh?: (() => Promise<unknown>) | undefined;
  children?: ReactNode;
}

export function AppShell({
  isOverlay,
  isWide,
  tabTitles,
  toolbar,
  banner,
  header,
  tabBar,
  onRefresh,
  children,
}: AppShellProps) {
  const location = useLocation();
  const { background, overlay } = useBackgroundOutlet(isOverlay);
  const [panels, registerPanel] = usePanelCount();
  const pathname = background?.context.location.pathname ?? location.pathname;
  const wide = isWide?.(pathname) ?? false;
  const covered = overlay !== null || panels > 0;
  const [pullRef, pull] = usePullToRefresh(
    onRefresh ?? neverRefresh,
    onRefresh !== undefined && !covered,
  );

  return (
    <ShellContext
      value={{
        pathname,
        wide,
        covered,
        titleFor: (path) => tabTitle(tabTitles, path),
        registerPanel,
      }}
    >
      <div className="flex min-h-dvh flex-col">
        {toolbar}
        {onRefresh === undefined ? null : (
          <PullIndicator
            distance={pull.distance}
            progress={pull.progress}
            refreshing={pull.phase === "refreshing"}
            settling={pull.settling}
          />
        )}
        <main
          ref={pullRef}
          className={cn(
            "relative mx-auto flex w-full flex-1 flex-col pt-1",
            wide ? "max-w-5xl gap-3" : "max-w-2xl gap-6 px-4",
            tabBar === undefined
              ? "pb-[calc(env(safe-area-inset-bottom)+2rem)]"
              : "pb-[calc(env(safe-area-inset-bottom)+6.5rem)]",
          )}
          style={{
            transform: pull.distance > 0 ? `translateY(${pull.distance}px)` : undefined,
            transition:
              pull.settling && !pull.reducedMotion
                ? "transform 280ms cubic-bezier(0.2, 0.8, 0.2, 1)"
                : undefined,
          }}
        >
          {banner}
          {background === null ? null : (
            <LocationProvider value={background.context}>
              {header}
              {background.outlet}
            </LocationProvider>
          )}
        </main>
        {tabBar}
        {overlay === null ? children : null}
        {overlay}
      </div>
    </ShellContext>
  );
}
