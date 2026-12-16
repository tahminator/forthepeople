import { PencilIcon, RefreshCwIcon, SearchIcon, SettingsIcon } from "lucide-react";
import { Link, useLocation, useNavigate } from "react-router";

import { Button } from "@/components/ui/button";
import { tabTitle } from "@/lib/back-label";
import { isSameDay } from "@/lib/calendar-time";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useIsScrolled } from "@/lib/hooks/use-is-scrolled";
import { useCalendars } from "@/lib/queries/calendars";

interface ToolbarProps {
  onRefresh?: (() => void) | undefined;
  refreshing?: boolean;
}

export function Toolbar({ onRefresh, refreshing = false }: ToolbarProps) {
  const scrolled = useIsScrolled();
  const location = useLocation();
  const navigate = useNavigate();
  const calendars = useCalendars();
  const { date, today, hasCustomDate, setDate } = useFocusedDate();
  const showToday = hasCustomDate && !isSameDay(date, today);
  const canCompose = calendars.data?.items.some((cal) => cal.writable) ?? false;

  const headerClass = [
    "sticky top-0 z-20 border-b border-transparent pt-[env(safe-area-inset-top)] transition-[background-color,border-color] duration-250",
    scrolled ? "toolbar-uniform" : "",
  ].join(" ");

  return (
    <header className={headerClass}>
      <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-between gap-2 px-4">
        <div>
          {showToday ? (
            <Button
              variant="secondary"
              size="sm"
              className="rounded-full"
              onClick={() => {
                setDate(null);
              }}
            >
              Today
            </Button>
          ) : null}
        </div>
        <div className="flex items-center rounded-full glass-sm">
          {onRefresh === undefined ? null : (
            <Button
              variant="ghost"
              size="icon-lg"
              className="hidden text-foreground [@media(hover:hover)_and_(pointer:fine)]:inline-flex"
              aria-label="Refresh"
              disabled={refreshing}
              onClick={onRefresh}
            >
              <RefreshCwIcon className={refreshing ? "animate-spin" : undefined} />
            </Button>
          )}
          <Button variant="ghost" size="icon-lg" className="text-foreground" asChild>
            <Link
              to="/search"
              state={{ backLabel: tabTitle(location.pathname) }}
              aria-label="Search"
            >
              <SearchIcon />
            </Link>
          </Button>
          <Button
            variant="ghost"
            size="icon-lg"
            className="text-foreground"
            aria-label="New event"
            disabled={!canCompose}
            onClick={() => {
              void navigate("/compose/new", {
                state: { backLabel: tabTitle(location.pathname) },
              });
            }}
          >
            <PencilIcon />
          </Button>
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
