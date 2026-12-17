import { Link, Outlet, useSearchParams } from "react-router";
import { z } from "zod";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Page } from "@forthepeople/ui/components/page";
import { Button } from "@forthepeople/ui/components/ui/button";

import { TransactionMapView } from "@/app/transactions/_components/transaction-map-view";
import { TransactionResults } from "@/app/transactions/_components/transaction-results";
import { TransactionSearchBar } from "@/app/transactions/_components/transaction-search";
import { TransactionsActions } from "@/app/transactions/_components/transactions-actions";
import { readTransactionSearch } from "@/lib/transaction-search";

const transactionsSearchSchema = z.object({
  accountId: z.uuid().optional(),
  hide: z.array(z.uuid()).default([]),
  view: z.enum(["list", "map"]),
});

export function TransactionsPage() {
  const [searchParams] = useSearchParams();
  const search = transactionsSearchSchema.safeParse({
    accountId: searchParams.get("accountId") ?? undefined,
    hide: searchParams.getAll("hide"),
    view: searchParams.get("view") === "map" ? "map" : "list",
  });

  if (!search.success) {
    return (
      <Page title="Transactions">
        <EmptyState
          title="Invalid account filter"
          action={
            <Button variant="outline" asChild>
              <Link to="/transactions">All accounts</Link>
            </Button>
          }
        />
      </Page>
    );
  }

  const { accountId, hide, view } = search.data;
  const filters = readTransactionSearch(searchParams);

  return (
    <Page
      title="Transactions"
      actions={<TransactionsActions accountId={accountId} hide={hide} view={view} />}
    >
      {view === "list" ? <TransactionSearchBar search={filters} /> : null}
      {view === "map" ? (
        <TransactionMapView accountId={accountId} excludeAccountId={hide} />
      ) : (
        <TransactionResults accountId={accountId} excludeAccountId={hide} search={filters} />
      )}
      <Outlet />
    </Page>
  );
}
