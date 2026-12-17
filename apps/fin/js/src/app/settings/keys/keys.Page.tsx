import { PanelPage } from "@forthepeople/ui/components/page";
import { FormCardSkeleton } from "@forthepeople/ui/components/skeletons";

import { AlpacaKeysCard } from "@/app/_components/provider-keys/alpaca-keys-card";
import { PlaidKeysCard } from "@/app/_components/provider-keys/plaid-keys-card";
import { useProviderKeys } from "@/lib/queries/provider-keys";

export function KeysPage() {
  const keys = useProviderKeys();

  return (
    <PanelPage
      title="Provider keys"
      backLabel="Settings"
      backTo="/settings"
      query={keys}
      skeleton={
        <>
          <FormCardSkeleton fields={3} label="Loading Plaid keys" />
          <FormCardSkeleton label="Loading Alpaca keys" />
        </>
      }
    >
      {(data) => (
        <>
          <PlaidKeysCard keys={data} />
          <AlpacaKeysCard alpaca={data.alpaca} />
        </>
      )}
    </PanelPage>
  );
}
