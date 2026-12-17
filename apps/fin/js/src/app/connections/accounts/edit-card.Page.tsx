import { useLocation, useNavigate, useParams } from "react-router";

import { PanelPage } from "@forthepeople/ui/components/page";
import { LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { accountEditPath } from "@/app/connections/_components/account-links";
import { CardArtPicker } from "@/app/connections/_components/card-art-picker";
import { useAccount } from "@/lib/queries/accounts";

export function AccountEditCardPage() {
  const { accountId = "" } = useParams();
  const account = useAccount(accountId);
  const navigate = useNavigate();
  const location = useLocation();
  const backLabel = "Edit account";

  const done = () => {
    if (location.key === "default") {
      void navigate(accountEditPath(accountId), { replace: true, preventScrollReset: true });
    } else {
      void navigate(-1);
    }
  };

  return (
    <PanelPage
      title="Choose card"
      backLabel={backLabel}
      backTo={accountEditPath(accountId)}
      query={account}
      skeleton={<ChooseCardSkeleton />}
    >
      {(data) => <CardArtPicker account={data} onDone={done} />}
    </PanelPage>
  );
}

function ChooseCardSkeleton() {
  return (
    <LoadingRegion label="Loading account">
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-1.5 px-1">
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-2/3" />
        </div>
        <div className="flex items-center gap-3 rounded-[26px] bg-card p-3">
          <Skeleton className="aspect-[1.586] w-20 rounded-lg" />
          <Skeleton className="h-4 w-28" />
        </div>
        <div className="flex gap-2">
          <Skeleton className="h-9 flex-1" />
          <Skeleton className="h-9 w-20" />
        </div>
      </div>
    </LoadingRegion>
  );
}
