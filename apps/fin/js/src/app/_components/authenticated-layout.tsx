import { AuthGate } from "@forthepeople/platform/components/auth-gate";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ListSkeleton, PageSkeleton } from "@forthepeople/ui/components/skeletons";

import { AppShell } from "@/app/_components/app-shell";
import { Onboarding } from "@/app/_components/onboarding";
import { SummaryCardSkeleton } from "@/components/skeletons";
import { useAlpacaSkipped } from "@/lib/hooks/use-alpaca-skipped";
import { useProviderKeys } from "@/lib/queries/provider-keys";

const pageSkeleton = (
  <PageSkeleton
    label="Loading fin"
    body={
      <>
        <SummaryCardSkeleton stats />
        <ListSkeleton header rows={4} />
      </>
    }
  />
);

function ProviderKeysGate({ userId }: { userId: string }) {
  const keys = useProviderKeys();
  const alpaca = useAlpacaSkipped(userId);

  return (
    <QueryContent query={keys} skeleton={pageSkeleton}>
      {(data) =>
        !data.plaid.configured || (!data.alpaca.configured && !alpaca.skipped) ? (
          <Onboarding keys={data} alpacaSkipped={alpaca.skipped} onSkipAlpaca={alpaca.skip} />
        ) : (
          <AppShell />
        )
      }
    </QueryContent>
  );
}

function SignedInShell() {
  const me = useMe();

  return me.data === undefined ? pageSkeleton : <ProviderKeysGate userId={me.data.id} />;
}

export function AuthenticatedLayout() {
  return (
    <AuthGate fallback={pageSkeleton}>
      <SignedInShell />
    </AuthGate>
  );
}
