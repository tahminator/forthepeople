import { Link, Outlet, useParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { Button } from "@forthepeople/ui/components/ui/button";

import { accountEditPath } from "@/app/connections/_components/account-links";
import { AccountView } from "@/app/connections/_components/account-view";

export function AccountPage() {
  const { accountId = "" } = useParams();

  return (
    <>
      <DetailPanel
        backLabel="Connections"
        backTo="/connections"
        trailing={
          <Button variant="ghost" className="h-11 rounded-full glass-sm px-4 text-primary" asChild>
            <Link to={accountEditPath(accountId)}>Edit</Link>
          </Button>
        }
      >
        <AccountView accountId={accountId} />
      </DetailPanel>
      <Outlet />
    </>
  );
}
