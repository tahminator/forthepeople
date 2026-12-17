import { useSyncExternalStore } from "react";
import { useNavigate, useSearchParams } from "react-router";

import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { formatDateParam, parseDateParam, shiftDate, startOfDay } from "@/lib/calendar-time";
import type { CalendarView } from "@/lib/calendar-time";

const storageKey = "cal:focused-date";
const listeners = new Set<() => void>();

function readStored(): string | null {
  try {
    return globalThis.sessionStorage.getItem(storageKey);
  } catch {
    return null;
  }
}

let focused: string | null = readStored();

function subscribe(onChange: () => void): () => void {
  listeners.add(onChange);

  return () => {
    listeners.delete(onChange);
  };
}

function getFocused(): string | null {
  return focused;
}

export function setFocusedDate(next: Date | null) {
  const value = next === null ? null : formatDateParam(next);

  if (value === focused) {
    return;
  }

  focused = value;

  try {
    if (value === null) {
      globalThis.sessionStorage.removeItem(storageKey);
    } else {
      globalThis.sessionStorage.setItem(storageKey, value);
    }
  } catch {
    focused = value;
  }

  for (const listener of listeners) {
    listener();
  }
}

export function useFocusedDate() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const today = startOfDay(new Date(useNow()));
  const stored = useSyncExternalStore(subscribe, getFocused);
  const parsed = parseDateParam(stored);
  const date =
    parsed !== null && formatDateParam(parsed) !== formatDateParam(today) ? parsed : today;

  const openDay = (day: Date) => {
    setFocusedDate(day);
    void navigate(`/day${searchParams.size === 0 ? "" : `?${searchParams.toString()}`}`);
  };

  const step = (view: CalendarView, direction: number) => {
    setFocusedDate(shiftDate(view, date, direction));
  };

  return {
    step,
    date,
    today,
    dateKey: formatDateParam(date),
    hasCustomDate: date !== today,
    setDate: setFocusedDate,
    openDay,
  };
}
