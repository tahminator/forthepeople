import { Outlet, useLocation } from "react-router";

import { ShellToolbar } from "@forthepeople/ui/components/shell-toolbar";
import { usePanelCount } from "@forthepeople/ui/lib/hooks/use-panel-count";
import { ShellContext } from "@forthepeople/ui/lib/shell-context";

import { ConnectPage } from "@/app/_components/connect/connect-page";

export function ConnectShell() {
  const { pathname } = useLocation();
  const [panels, registerPanel] = usePanelCount();

  return (
    <ShellContext
      value={{
        pathname,
        wide: false,
        covered: panels > 0,
        titleFor: () => "Back",
        registerPanel,
      }}
    >
      <div data-shell-background="" className="flex min-h-dvh flex-col">
        <ShellToolbar />
        <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col px-4 pb-[calc(env(safe-area-inset-bottom)+2rem)]">
          <ConnectPage />
        </main>
      </div>
      {pathname.startsWith("/settings") ? <Outlet /> : null}
    </ShellContext>
  );
}
