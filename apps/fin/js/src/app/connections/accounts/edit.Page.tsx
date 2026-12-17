import { Outlet, useLocation, useNavigate, useParams } from "react-router";

import { PanelPage } from "@forthepeople/ui/components/page";
import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { AccountEditForm } from "@/app/connections/_components/account-edit-form";
import { accountPath } from "@/app/connections/_components/account-links";
import { useAccount } from "@/lib/queries/accounts";

export function AccountEditPage() {
  const { accountId = "" } = useParams();
  const account = useAccount(accountId);
  const navigate = useNavigate();
  const location = useLocation();
  const backLabel = account.data?.displayName ?? "Account";

  const done = () => {
    if (location.key === "default") {
      void navigate(accountPath(accountId), { replace: true, preventScrollReset: true });
    } else {
      void navigate(-1);
    }
  };

  return (
    <>
      <PanelPage
        title="Edit account"
        backLabel={backLabel}
        backTo={accountPath(accountId)}
        query={account}
        skeleton={
          <LoadingRegion label="Loading account">
            <div className="flex flex-col gap-6">
              <ListSkeleton header rows={1} leading="none" trailing={false} subtitle={false} />
              <Skeleton className="h-10 w-full rounded-full" />
            </div>
          </LoadingRegion>
        }
      >
        {(data) => <AccountEditForm account={data} onDone={done} />}
      </PanelPage>
      <Outlet />
    </>
  );
}
