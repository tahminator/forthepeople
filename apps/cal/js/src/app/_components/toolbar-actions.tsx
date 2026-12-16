import { CalendarIcon, RefreshCwIcon, SearchIcon } from "lucide-react";
import { Link, useLocation } from "react-router";

import { accountInitial } from "@/app/_components/nav-drawer-account";
import { Button } from "@/components/ui/button";
import { tabTitle } from "@/lib/back-label";
import { formatDayOfMonth } from "@/lib/calendar-format";
import { useMe } from "@/lib/queries/me";
import { cn } from "@/lib/utils";

export const pointerFine = "[@media(hover:hover)_and_(pointer:fine)]:inline-flex";

interface ToolbarActionsProps {
  today: Date;
  refreshing: boolean;
  onRefresh?: (() => void) | undefined;
  onToday: () => void;
}

export function ToolbarActions({ today, refreshing, onRefresh, onToday }: ToolbarActionsProps) {
  const location = useLocation();
  const me = useMe();
  const backLabel = tabTitle(location.pathname);

  return (
    <>
      <div className="flex shrink-0 items-center rounded-full glass-sm">
        {onRefresh === undefined ? null : (
          <Button
            variant="ghost"
            size="icon-lg"
            className={cn("hidden text-foreground", pointerFine)}
            aria-label="Refresh"
            disabled={refreshing}
            onClick={onRefresh}
          >
            <RefreshCwIcon className={refreshing ? "animate-spin" : undefined} />
          </Button>
        )}
        <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
          <Link to="/search" state={{ backLabel }} aria-label="Search">
            <SearchIcon />
          </Link>
        </Button>
        <Button
          variant="ghost"
          size="icon-lg"
          className="text-foreground"
          aria-label="Today"
          onClick={onToday}
        >
          <span className="relative flex">
            <CalendarIcon />
            <span
              aria-hidden="true"
              className="absolute inset-x-0 bottom-0.75 text-center text-[0.5625rem] leading-none font-bold tabular-nums"
            >
              {formatDayOfMonth(today)}
            </span>
          </span>
        </Button>
      </div>
      <Link
        to="/settings"
        state={{ backLabel }}
        aria-label="Settings"
        className="flex size-11 shrink-0 items-center justify-center rounded-full bg-primary type-headline text-primary-foreground ring-2 ring-primary/40 ring-offset-2 ring-offset-background"
      >
        {accountInitial(me.data?.name ?? me.data?.email ?? "")}
      </Link>
    </>
  );
}
