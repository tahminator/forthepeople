import { RefreshCwIcon } from "lucide-react";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Switch } from "@forthepeople/ui/components/ui/switch";
import { cn } from "@forthepeople/ui/lib/utils";

import { CalendarDot } from "@/components/calendar-dot";
import { useUpdateCalendar } from "@/lib/queries/calendars";
import { useSyncAccounts } from "@/lib/queries/sync";
import type { Account, Calendar } from "@/lib/types/api";

export { AccountProfileSection } from "@/app/settings/accounts/_components/account-profile-section";
export { AccountRemoveButton } from "@/app/settings/accounts/_components/account-remove-button";

export function AccountCalendarsSection({ calendars }: { calendars: Calendar[] }) {
  const updateCalendar = useUpdateCalendar();

  if (calendars.length === 0) {
    return null;
  }

  return (
    <ListSection header="Calendars">
      {calendars.map((cal) => (
        <ListRow key={cal.id} className="justify-between py-2.5">
          <span className="flex min-w-0 items-center gap-2.5">
            <CalendarDot color={cal.color} />
            <span className="truncate type-body">{cal.name}</span>
          </span>
          <Switch
            checked={cal.visible}
            aria-label={`Show ${cal.name}`}
            onCheckedChange={(visible) => {
              updateCalendar.mutate({
                params: { path: { calendarId: cal.id } },
                body: { visible },
              });
            }}
          />
        </ListRow>
      ))}
    </ListSection>
  );
}

export function AccountSyncSection({ account }: { account: Account }) {
  const sync = useSyncAccounts();

  return (
    <ListSection header="Sync & Access">
      <ListRow className="justify-between py-2.5">
        <ListRowLabel
          title={`Status: ${account.status}`}
          subtitle={account.lastError ?? account.email}
        />
        <Button
          size="sm"
          variant="secondary"
          disabled={sync.isPending}
          onClick={() => {
            sync.mutate({ params: { query: { account: account.id } } });
          }}
        >
          <RefreshCwIcon className={cn("size-3.5", sync.isPending && "animate-spin")} />
          Sync
        </Button>
      </ListRow>
      <ListRow className="justify-between py-2.5">
        <ListRowLabel
          title="Google sign-in"
          subtitle="Re-authorize access if calendars stopped syncing"
        />
        <Button
          size="sm"
          variant={account.status === "needs_reauth" ? "default" : "outline"}
          onClick={() => {
            globalThis.location.assign(
              `/accounts/google/start?account=${account.id}&email=${encodeURIComponent(account.email)}`,
            );
          }}
        >
          Reconnect
        </Button>
      </ListRow>
    </ListSection>
  );
}
