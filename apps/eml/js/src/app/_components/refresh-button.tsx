import { RefreshCwIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { detectPlatform, isDesktopPlatform } from "@/lib/pwa/platform";
import { useIsSyncing, useSync } from "@/lib/queries/sync";

const desktopBrowser = isDesktopPlatform(
  detectPlatform(navigator.userAgent, navigator.maxTouchPoints),
);

export function RefreshButton({
  mailboxId,
  disabled,
}: {
  mailboxId: string | null;
  disabled: boolean;
}) {
  const sync = useSync();
  const syncing = useIsSyncing();

  if (!desktopBrowser) {
    return null;
  }

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className="hidden text-foreground [@media(hover:hover)_and_(pointer:fine)]:inline-flex"
      aria-label="Refresh"
      disabled={disabled}
      onClick={() => {
        sync.mutate({ mailboxId });
      }}
    >
      <RefreshCwIcon className={syncing ? "animate-spin" : undefined} />
    </Button>
  );
}
