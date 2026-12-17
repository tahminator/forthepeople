import { useMemo } from "react";
import { useLocation, useNavigate } from "react-router";
import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";
import { useShell } from "@forthepeople/ui/lib/hooks/use-shell";

import { useAccountScope } from "@/lib/hooks/use-account-scope";
import { useAccounts } from "@/lib/queries/accounts";
import { useCalendars } from "@/lib/queries/calendars";
import { isPendingEvent, useOpenEvent, usePrimeEvent } from "@/lib/queries/events";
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
  const primeEvent = usePrimeEvent();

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

  const backLabel = useShell().titleFor(location.pathname);

  const openEvent = async (event: Event) => {
    if (isPendingEvent(event)) {
      return;
    }

    if (event.id !== "") {
      primeEvent(event);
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
    accountsLoaded: accounts.isSuccess,
    accountsLimit: accounts.data?.limit ?? 10,
    calendars: calendarList,
    calendarColors,
    scope,
    selectedAccount,
    backLabel,
    canCompose: calendarList.some((cal) => cal.writable),
    openEvent: (event: Event) => {
      void openEvent(event);
    },
  };
}
