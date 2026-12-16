import { Columns3Icon, Columns4Icon, Grid3x3Icon, Rows3Icon, SquareIcon } from "lucide-react";
import type { ReactNode } from "react";
import { NavLink, useLocation } from "react-router";

import type { CalendarView } from "@/lib/calendar-time";
import { calendarViews, preservedViewSearch } from "@/lib/calendar-views";
import { cn } from "@/lib/utils";

const viewIcons: Record<CalendarView, ReactNode> = {
  schedule: <Rows3Icon />,
  day: <SquareIcon />,
  threeDay: <Columns3Icon />,
  week: <Columns4Icon />,
  month: <Grid3x3Icon />,
};

export const drawerRowClass =
  "mx-3 flex min-h-11 items-center gap-3.5 rounded-xl px-3.5 type-body outline-none active:bg-fill [&_svg]:size-5 [&_svg]:shrink-0";

export function NavDrawerViews({ onNavigate }: { onNavigate: () => void }) {
  const location = useLocation();
  const query = preservedViewSearch(location.search);

  return (
    <nav aria-label="Views" className="flex flex-col gap-0.5 pb-3">
      {calendarViews.map((entry) => (
        <NavLink
          key={entry.view}
          to={`${entry.path}${query}`}
          end
          onClick={onNavigate}
          className={({ isActive }) =>
            cn(
              drawerRowClass,
              isActive
                ? "bg-primary/12 font-semibold text-primary"
                : "text-foreground [&_svg]:text-muted-foreground",
            )
          }
        >
          {viewIcons[entry.view]}
          {entry.label}
        </NavLink>
      ))}
    </nav>
  );
}
