import { CalendarDaysIcon, CalendarIcon, CalendarRangeIcon, ListIcon } from "lucide-react";
import { ViewTransition } from "react";
import type { ReactNode } from "react";
import { NavLink, useLocation } from "react-router";

import { TAB_BAR_MODE } from "@/lib/tab-bar";
import { cn } from "@/lib/utils";

interface TabItemProps {
  to: string;
  label: string;
  icon: ReactNode;
}

function preservedSearch(search: string): string {
  const params = new URLSearchParams(search);
  const kept = new URLSearchParams();

  for (const key of ["date", "account"]) {
    const value = params.get(key);

    if (value !== null && value !== "") {
      kept.set(key, value);
    }
  }

  const encoded = kept.toString();

  return encoded === "" ? "" : `?${encoded}`;
}

function TabItem({ to, label, icon }: TabItemProps) {
  return (
    <NavLink
      to={to}
      end
      aria-label={label}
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

export function TabBar() {
  const location = useLocation();
  const query = preservedSearch(location.search);

  if (TAB_BAR_MODE === "hidden") {
    return null;
  }

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-6 pb-[max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)]">
      <nav
        aria-label="Primary"
        className="pointer-events-auto flex w-full max-w-sm gap-1 rounded-full glass p-1"
      >
        <TabItem to={`/${query}`} label="Schedule" icon={<ListIcon className="size-6" />} />
        <TabItem to={`/day${query}`} label="Day" icon={<CalendarDaysIcon className="size-6" />} />
        <TabItem
          to={`/week${query}`}
          label="Week"
          icon={<CalendarRangeIcon className="size-6" />}
        />
        <TabItem to={`/month${query}`} label="Month" icon={<CalendarIcon className="size-6" />} />
      </nav>
    </div>
  );
}
