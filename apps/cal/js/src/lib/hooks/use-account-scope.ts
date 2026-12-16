import { useCallback } from "react";
import { useSearchParams } from "react-router";

import type { Account, Calendar } from "@/lib/types/api";

export function useAccountScope(accounts: Account[], calendars: Calendar[]) {
  const [searchParams, setSearchParams] = useSearchParams();
  const raw = searchParams.get("account");

  const accountId =
    raw !== null && accounts.some((account) => account.id === raw) ? raw : undefined;

  const accountCalendars =
    accountId === undefined ? calendars : calendars.filter((cal) => cal.accountId === accountId);

  const label =
    accountId === undefined
      ? "All calendars"
      : (accounts.find((acc) => acc.id === accountId)?.displayName ??
        accounts.find((acc) => acc.id === accountId)?.email ??
        "Account");

  const setAccountScope = useCallback(
    (next?: string) => {
      setSearchParams(
        (prev) => {
          const updated = new URLSearchParams(prev);

          if (next === undefined || next === "all" || next === "") {
            updated.delete("account");
          } else {
            updated.set("account", next);
          }

          return updated;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  return {
    accountId,
    accountCalendars,
    label,
    setAccountScope,
  };
}
