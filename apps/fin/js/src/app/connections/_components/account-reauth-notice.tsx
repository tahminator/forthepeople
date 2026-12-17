import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";

import { ReconnectButton } from "@/app/connections/_components/connection-actions";

export function AccountReauthNotice({ connectionId }: { connectionId: string }) {
  return (
    <ListSection>
      <ListRow>
        <ListRowLabel
          title="Sign-in needed"
          subtitle="Balances and transactions pause until you reconnect."
        />
        <ReconnectButton connectionId={connectionId} />
      </ListRow>
    </ListSection>
  );
}
