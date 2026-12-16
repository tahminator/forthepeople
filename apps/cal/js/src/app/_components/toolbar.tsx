import { useState } from "react";
import { useLocation } from "react-router";

import { MonthPicker } from "@/app/_components/month-picker";
import { NavDrawer } from "@/app/_components/nav-drawer";
import { ToolbarActions } from "@/app/_components/toolbar-actions";
import { ToolbarTitle } from "@/app/_components/toolbar-title";
import { viewForPath } from "@/lib/calendar-views";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useIsScrolled } from "@/lib/hooks/use-is-scrolled";

type ToolbarPanel = "none" | "drawer" | "picker";

interface ToolbarProps {
  onRefresh?: (() => void) | undefined;
  refreshing?: boolean;
}

export function Toolbar({ onRefresh, refreshing = false }: ToolbarProps) {
  const scrolled = useIsScrolled();
  const location = useLocation();
  const { date, today, setDate, step } = useFocusedDate();
  const [panel, setPanel] = useState<ToolbarPanel>("none");
  const view = viewForPath(location.pathname);
  const pickerOpen = panel === "picker";
  let background = "";

  if (pickerOpen) {
    background = "bg-background";
  } else if (scrolled) {
    background = "toolbar-uniform";
  }

  return (
    <header
      className={`sticky top-0 z-20 border-b border-transparent pt-[env(safe-area-inset-top)] transition-[background-color,border-color] duration-250 ${background}`}
    >
      <div className="mx-auto flex h-13.5 max-w-5xl items-center gap-2 px-4">
        <ToolbarTitle
          date={date}
          today={today}
          onMenu={() => {
            setPanel("drawer");
          }}
          expanded={pickerOpen}
          onToggle={() => {
            setPanel(pickerOpen ? "none" : "picker");
          }}
          onStep={
            view === null || view === "schedule"
              ? undefined
              : (direction) => {
                  step(view, direction);
                }
          }
        />
        <ToolbarActions
          today={today}
          refreshing={refreshing}
          onRefresh={onRefresh}
          onToday={() => {
            setDate(null);
            setPanel("none");
          }}
        />
      </div>
      {pickerOpen ? (
        <MonthPicker
          date={date}
          today={today}
          onPick={(day) => {
            setDate(day);
            setPanel("none");
          }}
        />
      ) : null}
      <NavDrawer
        open={panel === "drawer"}
        onOpenChange={(open) => {
          setPanel(open ? "drawer" : "none");
        }}
      />
    </header>
  );
}
