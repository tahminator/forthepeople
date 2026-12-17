import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";

export function AddressRow({ email, provider }: { email: string; provider: string }) {
  return (
    <ListSection>
      <ListRow>
        <ListRowLabel title={email} subtitle={provider} />
      </ListRow>
    </ListSection>
  );
}
