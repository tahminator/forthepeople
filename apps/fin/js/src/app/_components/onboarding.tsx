import { GateLayout } from "@forthepeople/platform/components/gate-layout";
import { Button } from "@forthepeople/ui/components/ui/button";

import { AlpacaKeysCard } from "@/app/_components/provider-keys/alpaca-keys-card";
import { PlaidKeysCard } from "@/app/_components/provider-keys/plaid-keys-card";
import type { ProviderKeys } from "@/lib/types/api";

interface OnboardingProps {
  keys: ProviderKeys;
  alpacaSkipped: boolean;
  onSkipAlpaca: () => void;
}

function SkipAlpaca({ skipped, onSkip }: { skipped: boolean; onSkip: () => void }) {
  if (skipped) {
    return (
      <p className="px-1 text-center type-footnote text-muted-foreground">
        Alpaca skipped. Save your Plaid keys to continue.
      </p>
    );
  }

  return (
    <div className="flex flex-col items-center gap-1">
      <Button variant="ghost" onClick={onSkip}>
        Skip Alpaca for now
      </Button>
      <p className="px-1 text-center type-footnote text-muted-foreground">
        Investment charts use your brokerage’s prices until you add Alpaca keys from the key button
        in the toolbar.
      </p>
    </div>
  );
}

export function Onboarding({ keys, alpacaSkipped, onSkipAlpaca }: OnboardingProps) {
  return (
    <GateLayout
      title="Set up fin"
      intro="fin uses your own Plaid and Alpaca keys. Plaid is required; Alpaca adds live market prices to investment charts and can be added later. You can change both from the key button in the toolbar."
    >
      <PlaidKeysCard keys={keys} />
      <AlpacaKeysCard alpaca={keys.alpaca} />
      {keys.alpaca.configured ? null : <SkipAlpaca skipped={alpacaSkipped} onSkip={onSkipAlpaca} />}
    </GateLayout>
  );
}
