import {
  Calendar1Icon,
  CalendarDaysIcon,
  Columns3Icon,
  Columns4Icon,
  ListIcon,
} from "lucide-react";
import { ViewTransition } from "react";
import type { ReactNode } from "react";
import { NavLink, useLocation } from "react-router";

import type { CalendarView } from "@/lib/calendar-time";
import { calendarViews, preservedViewSearch, viewShortcuts } from "@/lib/calendar-views";
import { cn } from "@/lib/utils";

const viewIcons: Record<CalendarView, ReactNode> = {
  schedule: <ListIcon className="size-6" />,
  day: <Calendar1Icon className="size-6" />,
  threeDay: <Columns3Icon className="size-6" />,
  week: <Columns4Icon className="size-6" />,
  month: <CalendarDaysIcon className="size-6" />,
};

interface TabItemProps {
  to: string;
  label: string;
  shortcut: string;
  icon: ReactNode;
}

function TabItem({ to, label, shortcut, icon }: TabItemProps) {
  return (
    <NavLink
      to={to}
      end
      aria-label={label}
      aria-keyshortcuts={shortcut}
      title={`${label} (${shortcut.toUpperCase()})`}
      className={({ isActive }) =>
        cn(
          "relative isolate flex min-h-13.5 flex-1 items-center justify-center rounded-full transition-[color,transform] duration-150 outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:scale-[0.94] motion-reduce:transition-none motion-reduce:active:scale-100",
          isActive ? "text-primary" : "text-foreground",
        )
      }
    >
      {({ isActive }) => (
        <>
          {isActive ? (
            <ViewTransition name="tab-indicator" share="tab-indicator">
              <span aria-hidden="true" className="absolute inset-0 -z-10 rounded-full bg-fill" />
            </ViewTransition>
          ) : null}
          <span className="relative flex">{icon}</span>
        </>
      )}
    </NavLink>
  );
}

export function TabBar({ hidden }: { hidden: boolean }) {
  const location = useLocation();
  const query = preservedViewSearch(location.search);

  return (
    <div
      inert={hidden}
      className={cn(
        "pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-6 pb-[max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)] transition-[opacity,transform] duration-250 ease-out motion-reduce:transition-none",
        hidden ? "translate-y-6 opacity-0" : "translate-y-0 opacity-100",
      )}
    >
      <nav
        aria-label="Views"
        className={cn(
          "flex w-full max-w-sm gap-1 rounded-full glass p-1",
          hidden ? "pointer-events-none" : "pointer-events-auto",
        )}
      >
        {calendarViews.map((entry) => (
          <TabItem
            key={entry.view}
            to={`${entry.path}${query}`}
            label={entry.label}
            shortcut={viewShortcuts[entry.view]}
            icon={viewIcons[entry.view]}
          />
        ))}
      </nav>
    </div>
  );
}
