import { PencilIcon, SettingsIcon } from "lucide-react";
import { Link, useLocation } from "react-router";

import { RefreshButton } from "@/app/_components/refresh-button";
import { Button } from "@/components/ui/button";
import { tabTitle } from "@/lib/back-label";
import { useIsScrolled } from "@/lib/hooks/use-is-scrolled";
import { useMailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { useSyncOnOpen } from "@/lib/hooks/use-sync-on-open";
import { composePath } from "@/lib/mail-folders";
import { useSync } from "@/lib/queries/sync";

export function Toolbar() {
  const scrolled = useIsScrolled();
  const location = useLocation();
  const scope = useMailboxScope();
  const sync = useSync();

  useSyncOnOpen(scope.mailboxes.length > 0, () => {
    sync.mutate({ mailboxId: null, quiet: true });
  });

  const headerClass = [
    "sticky top-0 z-20 border-b border-transparent pt-[env(safe-area-inset-top)] transition-[background-color,border-color] duration-250",
    scrolled ? "toolbar-uniform" : "",
  ].join(" ");

  return (
    <header className={headerClass}>
      <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-end px-4">
        <div className="flex items-center rounded-full glass-sm">
          <RefreshButton mailboxId={scope.mailboxId} disabled={scope.mailboxes.length === 0} />
          {scope.mailboxes.length === 0 ? (
            <Button
              variant="ghost"
              size="icon-lg"
              className="text-foreground"
              aria-label="Compose"
              disabled
            >
              <PencilIcon />
            </Button>
          ) : (
            <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
              <Link to={composePath(scope.mailboxId)} aria-label="Compose">
                <PencilIcon />
              </Link>
            </Button>
          )}
          <span aria-hidden="true" className="h-5 w-px bg-foreground/15" />
          <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
            <Link
              to="/settings"
              state={{ backLabel: tabTitle(location.pathname) }}
              aria-label="Settings"
            >
              <SettingsIcon />
            </Link>
          </Button>
        </div>
      </div>
    </header>
  );
}
