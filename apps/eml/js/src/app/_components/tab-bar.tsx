import { InboxIcon } from "lucide-react";
import { ViewTransition } from "react";
import type { ReactNode } from "react";
import { NavLink } from "react-router";

import { TAB_BAR_MODE } from "@/lib/tab-bar";
import { cn } from "@/lib/utils";

interface TabItemProps {
  to: "/";
  label: string;
  icon: ReactNode;
  badge?: ReactNode;
}

function TabItem({ to, label, icon, badge }: TabItemProps) {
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
          <span className="relative flex">
            {icon}
            {badge}
          </span>
        </>
      )}
    </NavLink>
  );
}

export function TabBar() {
  if (TAB_BAR_MODE === "hidden") {
    return null;
  }

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-6 pb-[max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)]">
      <nav
        aria-label="Primary"
        className="pointer-events-auto flex w-full max-w-sm gap-1 rounded-full glass p-1"
      >
        <TabItem to="/" label="Inbox" icon={<InboxIcon className="size-6" />} />
      </nav>
    </div>
  );
}
