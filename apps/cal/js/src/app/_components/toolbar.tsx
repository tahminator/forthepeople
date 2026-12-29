import { CalendarIcon, PencilIcon, SearchIcon } from "lucide-react";
import { Link, useLocation } from "react-router";

import {
  ShellToolbar,
  ToolbarButton,
  ToolbarRefreshButton,
} from "@forthepeople/ui/components/shell-toolbar";
import { useShell } from "@forthepeople/ui/lib/hooks/use-shell";

import { useQuickCreate } from "@/app/_components/quick-create-provider";
import { formatDayOfMonth, periodTitle } from "@/lib/calendar-format";
import { viewDays, viewForPath } from "@/lib/calendar-views";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useCalendars } from "@/lib/queries/calendars";

function titleForView(onTasks: boolean): string {
  return onTasks ? "Tasks" : "";
}

interface ToolbarProps {
  refreshing: boolean;
  onRefresh: () => void;
}

export function Toolbar({ refreshing, onRefresh }: ToolbarProps) {
  const location = useLocation();
  const { pathname, titleFor } = useShell();
  const calendars = useCalendars();
  const { date, today, setDate } = useFocusedDate();
  const quick = useQuickCreate();
  const view = viewForPath(pathname);
  const onTasks = pathname === "/tasks";
  const backLabel = titleFor(location.pathname);
  const canCompose = calendars.data?.items.some((cal) => cal.writable) ?? false;

  return (
    <ShellToolbar
      title={view === null ? titleForView(onTasks) : periodTitle(view, viewDays(view, date), today)}
      actions={
        <>
          <ToolbarRefreshButton desktopOnly refreshing={refreshing} onRefresh={onRefresh} />
          {onTasks ? null : (
            <ToolbarButton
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
                  className="absolute inset-x-0 bottom-[3px] text-center text-[0.5rem] leading-none font-bold tabular-nums"
                >
                  {formatDayOfMonth(today)}
                </span>
              </span>
            </ToolbarButton>
          )}
          <ToolbarButton asChild>
            <Link to="/search" state={{ backLabel }} aria-label="Search" aria-keyshortcuts="/">
              <SearchIcon />
            </Link>
          </ToolbarButton>
          <ToolbarButton
            aria-label={onTasks ? "New task" : "New event"}
            aria-keyshortcuts="c"
            disabled={onTasks ? quick.taskLists.length === 0 : !canCompose}
            onClick={() => {
              quick.beginOn(date, today, onTasks ? "task" : "default");
            }}
          >
            <PencilIcon />
          </ToolbarButton>
        </>
      }
    />
  );
}
