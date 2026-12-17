import { useParams, useSearchParams } from "react-router";

import { ErrorState } from "@forthepeople/ui/components/error-state";
import { PanelPage } from "@forthepeople/ui/components/page";

import {
  AccountCalendarsSection,
  AccountProfileSection,
  AccountRemoveButton,
  AccountSyncSection,
} from "@/app/settings/accounts/_components/account-sections";
import { CalendarDetailSkeleton } from "@/components/skeletons";
import { useAccounts } from "@/lib/queries/accounts";
import { useCalendars } from "@/lib/queries/calendars";
import type { Account } from "@/lib/types/api";

function AccountDetailBody({
  account,
  refetch,
}: {
  account: Account | undefined;
  refetch: () => Promise<unknown>;
}) {
  const [searchParams] = useSearchParams();
  const calendars = useCalendars();

  if (account === undefined) {
    return (
      <ErrorState
        title="Account not found"
        error={new Error("This Google account is no longer connected.")}
        onRetry={refetch}
      />
    );
  }

  const accountCalendars = (calendars.data?.items ?? []).filter(
    (item) => item.accountId === account.id,
  );
  const connected = searchParams.get("connected") === "1";

  return (
    <div className="flex flex-col gap-6 pb-8">
      {connected ? (
        <div className="rounded-2xl bg-primary/10 px-4 py-3 type-subheadline text-primary">
          Account connected and syncing in the background.
        </div>
      ) : null}

      <AccountProfileSection account={account} />
      <AccountCalendarsSection calendars={accountCalendars} />
      <AccountSyncSection account={account} />
      <AccountRemoveButton account={account} />
    </div>
  );
}

export function AccountDetailPage() {
  const { accountId = "" } = useParams();
  const accounts = useAccounts();
  const account = accounts.data?.items.find((item) => item.id === accountId);

  return (
    <PanelPage
      title={account?.displayName ?? account?.email ?? "Account"}
      backLabel="Settings"
      backTo="/settings"
      query={accounts}
      skeleton={<CalendarDetailSkeleton />}
      errorTitle="Couldn’t load account"
    >
      {(data) => (
        <AccountDetailBody
          account={data.items.find((item) => item.id === accountId)}
          refetch={accounts.refetch}
        />
      )}
    </PanelPage>
  );
}
