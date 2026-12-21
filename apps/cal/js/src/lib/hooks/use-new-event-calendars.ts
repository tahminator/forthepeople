import { outOfOfficeCalendars } from "@/lib/out-of-office";
import { useAccounts } from "@/lib/queries/accounts";
import { useCalendars } from "@/lib/queries/calendars";
import type { Account, Calendar } from "@/lib/types/api";

function defaultCalendarId(accounts: Account[], calendars: Calendar[]): string {
  const writable = calendars.filter((cal) => cal.writable);
  const defaultAccount = accounts.find((account) => account.isDefault);
  const primary = writable.find((cal) => cal.isPrimary && cal.accountId === defaultAccount?.id);

  return primary?.id ?? writable[0]?.id ?? "";
}

export function useNewEventCalendars() {
  const accounts = useAccounts();
  const calendars = useCalendars();
  const items = calendars.data?.items ?? [];
  const accountItems = accounts.data?.items ?? [];

  return {
    calendars: items,
    outOfOfficeCalendars: outOfOfficeCalendars(accountItems, items),
    defaultCalendarId: defaultCalendarId(accountItems, items),
  };
}
