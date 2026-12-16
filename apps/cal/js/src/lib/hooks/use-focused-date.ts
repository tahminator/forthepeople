import { useCallback } from "react";
import { useSearchParams } from "react-router";

import { formatDateParam, parseDateParam, startOfDay } from "@/lib/calendar-time";
import { useNow } from "@/lib/hooks/use-now";

export function useFocusedDate() {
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

  return { date, today, dateKey: formatDateParam(date), hasCustomDate: parsed !== null, setDate };
}
