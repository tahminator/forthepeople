import { CalendarIcon, RefreshCwIcon, SearchIcon, SettingsIcon } from "lucide-react";
import { Link, useLocation } from "react-router";

import { Button } from "@/components/ui/button";
import { tabTitle } from "@/lib/back-label";
import { formatDayOfMonth } from "@/lib/calendar-format";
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
  const backLabel = tabTitle(location.pathname);

  return (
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
      <span aria-hidden="true" className="h-5 w-px bg-foreground/15" />
      <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
        <Link to="/settings" state={{ backLabel }} aria-label="Settings">
          <SettingsIcon />
        </Link>
      </Button>
    </div>
  );
}
