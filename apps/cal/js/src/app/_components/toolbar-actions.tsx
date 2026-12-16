import { CalendarIcon, PencilIcon, RefreshCwIcon, SearchIcon, SettingsIcon } from "lucide-react";
import { Link, useLocation } from "react-router";

import { Button } from "@/components/ui/button";
import { tabTitle } from "@/lib/back-label";
import { formatDayOfMonth } from "@/lib/calendar-format";
import { newEventPath } from "@/lib/compose-path";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useCalendars } from "@/lib/queries/calendars";
import { cn } from "@/lib/utils";

export const pointerFine = "[@media(hover:hover)_and_(pointer:fine)]:inline-flex";

const toolbarButton = "size-12 text-foreground [&_svg]:size-6";

interface ToolbarActionsProps {
  refreshing: boolean;
  onRefresh?: (() => void) | undefined;
}

export function ToolbarActions({ refreshing, onRefresh }: ToolbarActionsProps) {
  const location = useLocation();
  const calendars = useCalendars();
  const { date, today, setDate } = useFocusedDate();
  const backLabel = tabTitle(location.pathname);
  const canCompose = calendars.data?.items.some((cal) => cal.writable) ?? false;

  return (
    <div className="flex shrink-0 items-center rounded-full glass-sm">
      {onRefresh === undefined ? null : (
        <Button
          variant="ghost"
          size="icon-lg"
          className={cn("hidden", toolbarButton, pointerFine)}
          aria-label="Refresh"
          disabled={refreshing}
          onClick={onRefresh}
        >
          <RefreshCwIcon className={refreshing ? "animate-spin" : undefined} />
        </Button>
      )}
      <Button
        variant="ghost"
        size="icon-lg"
        className={toolbarButton}
        aria-label="Today"
        aria-keyshortcuts="t"
        onClick={() => {
          setDate(null);
        }}
      >
        <span className="relative flex">
          <CalendarIcon />
          <span
            aria-hidden="true"
            className="absolute inset-x-0 bottom-1 text-center text-[0.625rem] leading-none font-bold tabular-nums"
          >
            {formatDayOfMonth(today)}
          </span>
        </span>
      </Button>
      <Button variant="ghost" size="icon-lg" className={toolbarButton} asChild>
        <Link to="/search" state={{ backLabel }} aria-label="Search" aria-keyshortcuts="/">
          <SearchIcon />
        </Link>
      </Button>
      {canCompose ? (
        <Button variant="ghost" size="icon-lg" className={toolbarButton} asChild>
          <Link
            to={newEventPath(date, today)}
            state={{ backLabel }}
            aria-label="New event"
            aria-keyshortcuts="c"
          >
            <PencilIcon />
          </Link>
        </Button>
      ) : (
        <Button
          variant="ghost"
          size="icon-lg"
          className={toolbarButton}
          aria-label="New event"
          disabled
        >
          <PencilIcon />
        </Button>
      )}
      <span aria-hidden="true" className="h-6 w-px bg-foreground/15" />
      <Button variant="ghost" size="icon-lg" className={toolbarButton} asChild>
        <Link to="/settings" state={{ backLabel }} aria-label="Settings">
          <SettingsIcon />
        </Link>
      </Button>
    </div>
  );
}
