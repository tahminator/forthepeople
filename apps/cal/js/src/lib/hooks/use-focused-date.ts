import { useCallback } from "react";
import { useNavigate, useSearchParams } from "react-router";

import { formatDateParam, parseDateParam, shiftDate, startOfDay } from "@/lib/calendar-time";
import type { CalendarView } from "@/lib/calendar-time";
import { useNow } from "@/lib/hooks/use-now";

export function useFocusedDate() {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const today = startOfDay(new Date(useNow()));
  const parsed = parseDateParam(searchParams.get("date"));
  const date = parsed ?? today;

  const setDate = useCallback(
    (next: Date | null) => {
      setSearchParams(
        (prev) => {
          const updated = new URLSearchParams(prev);

          if (next === null) {
            updated.delete("date");
          } else {
            updated.set("date", formatDateParam(next));
          }

          return updated;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  const openDay = (day: Date) => {
    const params = new URLSearchParams(searchParams);

    params.set("date", formatDateParam(day));
    void navigate(`/day?${params.toString()}`);
  };

  const step = (view: CalendarView, direction: number) => {
    setDate(shiftDate(view, date, direction));
  };

  return {
    step,
    date,
    today,
    dateKey: formatDateParam(date),
    hasCustomDate: parsed !== null,
    setDate,
    openDay,
  };
}
