import { useParams, useSearchParams } from "react-router";

import {
  AccountCalendarsSection,
  AccountProfileSection,
  AccountRemoveButton,
  AccountSyncSection,
} from "@/app/settings/accounts/_components/account-sections";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { DetailListSkeleton } from "@/components/skeletons";
import { useAccounts } from "@/lib/queries/accounts";
import { useCalendars } from "@/lib/queries/calendars";

function AccountDetailBody({ accountId }: { accountId: string }) {
  const [searchParams] = useSearchParams();
  const accounts = useAccounts();
  const calendars = useCalendars();
  const account = accounts.data?.items.find((item) => item.id === accountId);

  if (accounts.isPending) {
    return <DetailListSkeleton />;
  }

  if (accounts.isError) {
    return (
      <ErrorState title="Couldn’t load account" error={accounts.error} onRetry={accounts.refetch} />
    );
  }

  if (account === undefined) {
    return (
      <ErrorState
        title="Account not found"
        error={new Error("This Google account is no longer connected.")}
        onRetry={accounts.refetch}
      />
    );
  }

  const accountCalendars = (calendars.data?.items ?? []).filter(
    (item) => item.accountId === accountId,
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
    <DetailPanel
      title={account?.displayName ?? account?.email ?? "Account"}
      backLabel="Settings"
      backTo="/settings"
    >
      <AccountDetailBody accountId={accountId} />
    </DetailPanel>
  );
}
