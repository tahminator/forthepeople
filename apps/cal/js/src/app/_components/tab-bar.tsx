import {
  Calendar1Icon,
  CalendarDaysIcon,
  Columns3Icon,
  Columns4Icon,
  ListIcon,
  ListTodoIcon,
} from "lucide-react";
import type { ReactNode } from "react";
import { useLocation } from "react-router";

import { TabBar as SharedTabBar } from "@forthepeople/ui/components/tab-bar";

import type { CalendarView } from "@/lib/calendar-time";
import { calendarViews, preservedViewSearch, viewShortcuts } from "@/lib/calendar-views";

const viewIcons: Record<CalendarView, ReactNode> = {
  schedule: <ListIcon className="size-6" />,
  day: <Calendar1Icon className="size-6" />,
  threeDay: <Columns3Icon className="size-6" />,
  week: <Columns4Icon className="size-6" />,
  month: <CalendarDaysIcon className="size-6" />,
};

export function TabBar() {
  const location = useLocation();
  const query = preservedViewSearch(location.search);

  return (
    <SharedTabBar
      label="Views"
      items={[
        ...calendarViews.map((entry) => ({
          to: `${entry.path}${query}`,
          label: entry.label,
          shortcut: viewShortcuts[entry.view],
          icon: viewIcons[entry.view],
        })),
        { to: `/tasks${query}`, label: "Tasks", icon: <ListTodoIcon className="size-6" /> },
      ]}
    />
  );
}
