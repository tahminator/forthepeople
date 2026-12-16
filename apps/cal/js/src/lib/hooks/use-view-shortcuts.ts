import { useLocation, useNavigate } from "react-router";
import type { NavigateFunction } from "react-router";

import type { CalendarView } from "@/lib/calendar-time";
import { calendarViews, preservedViewSearch, viewShortcuts } from "@/lib/calendar-views";
import { useKeyboardShortcuts } from "@/lib/hooks/use-keyboard-shortcuts";

interface ViewShortcutActions {
  today: () => void;
  step: (direction: number) => void;
  composeTo: string | undefined;
  backLabel: string;
}

function stepHandlers(view: CalendarView, step: (direction: number) => void) {
  if (view === "schedule") {
    return [];
  }

  const previous = () => {
    step(-1);
  };
  const following = () => {
    step(1);
  };

  return [
    ["ArrowLeft", previous],
    ["k", previous],
    ["ArrowRight", following],
    ["j", following],
  ] as const;
}

function viewHandlers(navigate: NavigateFunction, query: string) {
  return calendarViews.map(
    (entry) =>
      [
        viewShortcuts[entry.view],
        () => {
          void navigate(`${entry.path}${query}`);
        },
      ] as const,
  );
}

export function useViewShortcuts(
  view: CalendarView,
  enabled: boolean,
  actions: ViewShortcutActions,
) {
  const navigate = useNavigate();
  const location = useLocation();
  const { composeTo, backLabel } = actions;
  const handlers = new Map<string, () => void>([
    ["t", actions.today],
    [
      "/",
      () => {
        void navigate("/search", { state: { backLabel } });
      },
    ],
    ...stepHandlers(view, actions.step),
    ...viewHandlers(navigate, preservedViewSearch(location.search)),
  ]);

  if (composeTo !== undefined) {
    handlers.set("c", () => {
      void navigate(composeTo, { state: { backLabel } });
    });
  }

  useKeyboardShortcuts(enabled, handlers);
}
