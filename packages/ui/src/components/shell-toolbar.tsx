import { RefreshCwIcon, SettingsIcon } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { Link, useLocation } from "react-router";

import { ActivityIndicator } from "@forthepeople/ui/components/activity-indicator";
import { Button } from "@forthepeople/ui/components/ui/button";
import { useIsScrolled } from "@forthepeople/ui/lib/hooks/use-is-scrolled";
import { useShell } from "@forthepeople/ui/lib/hooks/use-shell";
import { cn } from "@forthepeople/ui/lib/utils";

export function ToolbarButton({ className, ...props }: ComponentProps<typeof Button>) {
  return (
    <Button
      data-toolbar-action=""
      variant="ghost"
      size="icon-lg"
      className={cn("text-foreground", className)}
      {...props}
    />
  );
}

function ToolbarDivider() {
  return (
    <span
      aria-hidden="true"
      className="hidden h-5 w-px bg-foreground/15 group-has-[[data-toolbar-action]:not([data-desktop-only])]/pill:block [@media(hover:hover)_and_(pointer:fine)]:block"
    />
  );
}

interface ToolbarRefreshButtonProps {
  label?: string;
  refreshing: boolean;
  disabled?: boolean;
  desktopOnly?: boolean;
  onRefresh: () => void;
}

export function ToolbarRefreshButton({
  label = "Refresh",
  refreshing,
  disabled = false,
  desktopOnly = false,
  onRefresh,
}: ToolbarRefreshButtonProps) {
  return (
    <ToolbarButton
      data-desktop-only={desktopOnly ? "" : undefined}
      className={
        desktopOnly ? "hidden [@media(hover:hover)_and_(pointer:fine)]:inline-flex" : undefined
      }
      aria-label={label}
      disabled={refreshing || disabled}
      onClick={onRefresh}
    >
      {refreshing ? <ActivityIndicator /> : <RefreshCwIcon />}
    </ToolbarButton>
  );
}

interface ShellToolbarProps {
  title?: string;
  actions?: ReactNode;
}

export function ShellToolbar({ title = "", actions }: ShellToolbarProps) {
  const scrolled = useIsScrolled();
  const location = useLocation();
  const { wide, titleFor } = useShell();

  return (
    <header
      className={cn(
        "sticky top-0 z-20 border-b border-transparent pt-[env(safe-area-inset-top)] transition-[background-color,border-color] duration-250",
        scrolled && !wide && "toolbar-uniform",
        wide && "bg-background",
      )}
    >
      <div
        className={cn(
          "mx-auto flex h-13.5 items-center justify-between gap-3 px-4",
          wide ? "max-w-5xl" : "max-w-2xl",
        )}
      >
        <span
          aria-hidden={!scrolled}
          className={cn(
            "min-w-0 truncate pl-1 type-headline font-semibold transition-[opacity,transform] duration-200 motion-reduce:transition-none",
            scrolled && title !== "" ? "translate-y-0 opacity-100" : "translate-y-1 opacity-0",
          )}
        >
          {title}
        </span>
        <div className="group/pill flex shrink-0 items-center rounded-full glass-sm">
          {actions}
          {actions === undefined ? null : <ToolbarDivider />}
          <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
            <Link
              to="/settings"
              state={{ backLabel: titleFor(location.pathname) }}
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
