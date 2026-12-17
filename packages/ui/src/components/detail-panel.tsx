import { ChevronLeftIcon, XIcon } from "lucide-react";
import { useState } from "react";
import type { ReactNode } from "react";
import { useLocation, useNavigate } from "react-router";
import type { To } from "react-router";

import { PageHeader } from "@forthepeople/ui/components/page-header";
import { Button } from "@forthepeople/ui/components/ui/button";
import { useScrollLock } from "@forthepeople/ui/lib/hooks/use-scroll-lock";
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

  useScrollLock(panelRef);
  useShellPanel();

  return (
    <div
      ref={panelRef}
      data-scroll-lock=""
      {...handlers}
      style={motion === "push" ? undefined : { transformOrigin: origin }}
      className={cn(
        "fixed inset-0 z-25 overflow-y-auto overscroll-contain bg-background",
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
