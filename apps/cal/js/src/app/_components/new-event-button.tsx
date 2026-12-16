import { PlusIcon } from "lucide-react";
import { useLocation, useNavigate } from "react-router";

import { tabTitle } from "@/lib/back-label";
import { isSameDay } from "@/lib/calendar-time";
import { viewForPath } from "@/lib/calendar-views";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useCalendars } from "@/lib/queries/calendars";

const defaultStartHour = 9;

function composePath(date: Date, today: Date): string {
  if (isSameDay(date, today)) {
    return "/compose/new";
  }

  const start = new Date(date.getFullYear(), date.getMonth(), date.getDate(), defaultStartHour);

  return `/compose/new?start=${encodeURIComponent(start.toISOString())}`;
}

export function NewEventButton() {
  const location = useLocation();
  const navigate = useNavigate();
  const calendars = useCalendars();
  const { date, today } = useFocusedDate();
  const canCompose = calendars.data?.items.some((cal) => cal.writable) ?? false;

  if (!canCompose || viewForPath(location.pathname) === null) {
    return null;
  }

  return (
    <button
      type="button"
      aria-label="New event"
      onClick={() => {
        void navigate(composePath(date, today), {
          state: { backLabel: tabTitle(location.pathname) },
        });
      }}
      className="fixed right-5 bottom-[max(calc(env(safe-area-inset-bottom)+0.5rem),1.25rem)] z-30 flex size-13 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-[0_8px_24px_rgba(0,136,255,0.32)] transition-transform outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:scale-95"
    >
      <PlusIcon aria-hidden="true" className="size-6" />
    </button>
  );
}
