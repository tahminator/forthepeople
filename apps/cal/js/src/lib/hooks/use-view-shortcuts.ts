import { useLocation, useNavigate } from "react-router";
import type { NavigateFunction } from "react-router";

import type { CalendarView } from "@/lib/calendar-time";
import { calendarViews, preservedViewSearch, viewShortcuts } from "@/lib/calendar-views";
import { useKeyboardShortcuts } from "@/lib/hooks/use-keyboard-shortcuts";

interface ViewShortcutActions {
  today: () => void;
  step: (direction: number) => void;
  compose: (() => void) | undefined;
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
  const { compose, backLabel } = actions;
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

  if (compose !== undefined) {
    handlers.set("c", compose);
  }

  useKeyboardShortcuts(enabled, handlers);
}
