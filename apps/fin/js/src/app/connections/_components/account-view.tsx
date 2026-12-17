import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { AccountBalances } from "@/app/connections/_components/account-balances";
import { AccountDetails } from "@/app/connections/_components/account-details";
import { AccountHero } from "@/app/connections/_components/account-hero";
import { AccountImportSection } from "@/app/connections/_components/account-import";
import { AccountReauthNotice } from "@/app/connections/_components/account-reauth-notice";
import { AccountRecentTransactions } from "@/app/connections/_components/account-recent-transactions";
import { useAccount } from "@/lib/queries/accounts";
import { useConnections } from "@/lib/queries/connections";

function AccountViewSkeleton() {
  return (
    <div className="flex flex-col items-center gap-4 px-4 pt-2" aria-label="Loading account">
      <Skeleton className="aspect-[1.586] w-3/5 max-w-72 rounded-xl" />
      <Skeleton className="h-7 w-48" />
      <Skeleton className="h-4 w-36" />
    </div>
  );
}

export function AccountView({ accountId }: { accountId: string }) {
  const account = useAccount(accountId);
  const connections = useConnections();

  return (
    <QueryContent query={account} skeleton={<AccountViewSkeleton />}>
      {(data) => {
        const connection = connections.data?.find((item) => item.id === data.connectionId);

        return (
          <>
            <AccountHero account={data} />
            {connection?.status === "needs_reauth" ? (
              <AccountReauthNotice connectionId={connection.id} />
            ) : null}
            <AccountBalances account={data} />
            <AccountRecentTransactions accountId={data.id} />
            <AccountImportSection accountId={data.id} />
            <AccountDetails account={data} connection={connection} />
          </>
        );
      }}
    </QueryContent>
  );
}
