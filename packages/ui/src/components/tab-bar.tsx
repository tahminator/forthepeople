import { ViewTransition } from "react";
import type { ReactNode } from "react";
import { NavLink } from "react-router";

import { Badge } from "@forthepeople/ui/components/ui/badge";
import { useShell } from "@forthepeople/ui/lib/hooks/use-shell";
import { cn } from "@forthepeople/ui/lib/utils";

export interface TabBarItem {
  to: string;
  label: string;
  icon: ReactNode;
  badgeCount?: number;
  shortcut?: string;
  end?: boolean;
  active?: boolean;
}

function shortcutProps(label: string, shortcut: string | undefined) {
  if (shortcut === undefined) {
    return {};
  }

  return { "aria-keyshortcuts": shortcut, title: `${label} (${shortcut.toUpperCase()})` };
}

function CountBadge({ count }: { count: number }) {
  return (
    <Badge
      variant="destructive"
      className="absolute -right-2.5 -bottom-1.5 h-4.5 min-w-4.5 bg-destructive px-1 type-caption2 text-white"
    >
      {count}
    </Badge>
  );
}

function TabItem({
  to,
  label,
  icon,
  badgeCount = 0,
  shortcut,
  end = true,
  active = false,
}: TabBarItem) {
  return (
    <NavLink
      to={to}
      end={end}
      aria-label={label}
      {...shortcutProps(label, shortcut)}
      className={({ isActive }) =>
        cn(
          "relative isolate flex min-h-13.5 flex-1 items-center justify-center rounded-full transition-[color,transform] duration-150 outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:scale-[0.94] motion-reduce:transition-none motion-reduce:active:scale-100",
          isActive || active ? "text-primary" : "text-foreground",
        )
      }
    >
      {({ isActive }) => (
        <>
          {isActive || active ? (
            <ViewTransition name="tab-indicator" share="tab-indicator">
              <span aria-hidden="true" className="absolute inset-0 -z-10 rounded-full bg-fill" />
            </ViewTransition>
          ) : null}
          <span className="relative flex">
            {icon}
            {badgeCount > 0 ? <CountBadge count={badgeCount} /> : null}
          </span>
        </>
      )}
    </NavLink>
  );
}

interface TabBarProps {
  label: string;
  items: TabBarItem[];
}

export function TabBar({ label, items }: TabBarProps) {
  const { covered: hidden } = useShell();

  return (
    <div
      inert={hidden}
      className={cn(
        "pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-6 pb-[max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)] transition-[opacity,transform] duration-250 ease-out motion-reduce:transition-none",
        hidden ? "translate-y-6 opacity-0" : "translate-y-0 opacity-100",
      )}
    >
      <nav
        aria-label={label}
        className={cn(
          "flex w-full max-w-sm gap-1 rounded-full glass p-1",
          hidden ? "pointer-events-none" : "pointer-events-auto",
        )}
      >
        {items.map((item) => (
          <TabItem key={item.label} {...item} />
        ))}
      </nav>
    </div>
  );
}
