import { Link } from "react-router";

import { Button } from "@forthepeople/ui/components/ui/button";

import { TransactionsFilter } from "@/app/transactions/_components/transactions-filter";
import { TransactionsViewToggle } from "@/app/transactions/_components/transactions-view-toggle";
import { hideSearchParams } from "@/lib/search-params";

function allAccountsSearch(hide: string[], view: "list" | "map"): string {
  const params = hideSearchParams(hide);

  if (view === "map") {
    params.set("view", "map");
  }

  return params.toString();
}

interface TransactionsActionsProps {
  accountId: string | undefined;
  hide: string[];
  view: "list" | "map";
}

export function TransactionsActions({ accountId, hide, view }: TransactionsActionsProps) {
  return (
    <>
      <TransactionsViewToggle view={view} />
      {accountId === undefined ? (
        <TransactionsFilter />
      ) : (
        <Button variant="outline" className="rounded-full" asChild>
          <Link to={{ pathname: "/transactions", search: allAccountsSearch(hide, view) }}>
            All accounts
          </Link>
        </Button>
      )}
    </>
  );
}
