import { useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { toast } from "sonner";

import { tabTitle } from "@/lib/back-label";
import { errorMessage } from "@/lib/errors";
import { useAccountScope } from "@/lib/hooks/use-account-scope";
import { useAccounts } from "@/lib/queries/accounts";
import { useCalendars } from "@/lib/queries/calendars";
import { useOpenEvent } from "@/lib/queries/events";
import type { Account, Event } from "@/lib/types/api";

function findAccount(accounts: Account[], accountId: string | undefined): Account | undefined {
  return accountId === undefined ? undefined : accounts.find((account) => account.id === accountId);
}

export function useCalendarState() {
  const navigate = useNavigate();
  const location = useLocation();
  const accounts = useAccounts();
  const calendars = useCalendars();
  const openEventMutation = useOpenEvent();
  const [switcherOpen, setSwitcherOpen] = useState(false);

  const accountList = accounts.data?.items ?? [];
  const calendarItems = calendars.data?.items;
  const calendarList = useMemo(() => calendarItems ?? [], [calendarItems]);
  const scope = useAccountScope(accountList, calendarList);
  const selectedAccount = findAccount(accountList, scope.accountId);

  const calendarColors = useMemo(() => {
    const map = new Map<string, string>();

    for (const cal of calendarList) {
      map.set(cal.id, cal.color);
    }

    return map;
  }, [calendarList]);

  const backLabel = tabTitle(location.pathname);

  const openEvent = async (event: Event) => {
    if (event.id !== "") {
      await navigate(`/events/${event.id}`, { state: { backLabel } });

      return;
    }

    try {
      const stored = await openEventMutation.mutateAsync({
        body: { calendarId: event.calendarId, externalId: event.externalId },
      });

      if (stored.id !== "") {
        await navigate(`/events/${stored.id}`, { state: { backLabel } });
      }
    } catch (error) {
      toast.error("Couldn’t open event", { description: errorMessage(error) });
    }
  };

  return {
    accounts: accountList,
    accountsLimit: accounts.data?.limit ?? 10,
    calendars: calendarList,
    calendarColors,
    scope,
    selectedAccount,
    switcherOpen,
    setSwitcherOpen,
    openEvent: (event: Event) => {
      void openEvent(event);
    },
    composeAt: (start: Date) => {
      const hasWritable = calendarList.some((cal) => cal.writable);

      if (!hasWritable) {
        return;
      }

      void navigate(`/compose/new?start=${encodeURIComponent(start.toISOString())}`, {
        state: { backLabel },
      });
    },
  };
}
