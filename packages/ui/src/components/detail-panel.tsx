import { ChevronLeftIcon, XIcon } from "lucide-react";
import { useState } from "react";
import type { ReactNode } from "react";
import { useLocation, useNavigate } from "react-router";
import type { To } from "react-router";

import { PageHeader } from "@forthepeople/ui/components/page-header";
import { Button } from "@forthepeople/ui/components/ui/button";
import { usePanelScroll } from "@forthepeople/ui/lib/hooks/use-panel-scroll";
import { useShellPanel } from "@forthepeople/ui/lib/hooks/use-shell-panel";
import { useSwipeBack } from "@forthepeople/ui/lib/hooks/use-swipe-back";
import type { PanelMotion } from "@forthepeople/ui/lib/hooks/use-swipe-back";
import { pointerOrigin } from "@forthepeople/ui/lib/pointer-origin";
import { cn } from "@forthepeople/ui/lib/utils";

export interface DetailPanelProps {
  title?: string | undefined;
  backLabel: string;
  backTo: To;
  actions?: ReactNode;
  trailing?: ReactNode;
  dismiss?: "back" | "close";
  motion?: PanelMotion;
  scroll?: "panel" | "document";
  children: ReactNode;
}

export function DetailPanel({
  title,
  backLabel,
  backTo,
  actions,
  trailing,
  dismiss = "back",
  motion = "push",
  scroll = "panel",
  children,
}: DetailPanelProps) {
  const navigate = useNavigate();
  const location = useLocation();
  const [origin] = useState(pointerOrigin);
  const { panelRef, back, handlers } = useSwipeBack(() => {
    if (location.key === "default") {
      void navigate(backTo, { replace: true, preventScrollReset: true });
    } else {
      void navigate(-1);
    }
  }, motion);

  const documentScroll = scroll === "document";

  usePanelScroll(panelRef, documentScroll);
  useShellPanel();

  return (
    <div
      ref={panelRef}
      data-scroll-lock={documentScroll ? undefined : ""}
      {...handlers}
      style={motion === "push" ? undefined : { transformOrigin: origin }}
      className={cn(
        "z-25 bg-background",
        documentScroll ? "relative min-h-dvh" : "fixed inset-0 overflow-y-auto overscroll-contain",
        motion === "push" && "animate-push-in shadow-[-12px_0_32px_rgba(0,0,0,0.18)]",
        motion === "zoom" && "animate-zoom-in shadow-[0_12px_48px_rgba(0,0,0,0.22)]",
      )}
    >
      <header className="sticky top-0 z-10 pt-[env(safe-area-inset-top)]">
        <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-between gap-3 px-4">
          {dismiss === "close" ? (
            <Button
              variant="ghost"
              size="icon-lg"
              className="rounded-full glass-sm text-foreground"
              aria-label="Close"
              onClick={back}
            >
              <XIcon className="size-6" />
            </Button>
          ) : (
            <Button
              variant="ghost"
              className="h-11 gap-0.5 rounded-full glass-sm pr-4 pl-2 text-primary"
              onClick={back}
            >
              <ChevronLeftIcon className="size-6" />
              <span className="max-w-48 truncate">{backLabel}</span>
            </Button>
          )}
          {trailing}
        </div>
      </header>
      <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+2rem)]">
        {title === undefined ? null : <PageHeader title={title} actions={actions} />}
        {children}
      </div>
    </div>
  );
}
