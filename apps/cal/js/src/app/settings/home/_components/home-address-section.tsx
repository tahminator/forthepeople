import { HouseIcon } from "lucide-react";

import { ListButtonRow, ListRow, ListSection } from "@forthepeople/ui/components/list-section";

interface HomeAddressSectionProps {
  address: string;
  disabled: boolean;
  onRemove: () => void;
}

export function HomeAddressSection({ address, disabled, onRemove }: HomeAddressSectionProps) {
  return (
    <ListSection
      header="Home address"
      footer="Leave times and directions to your events start here."
    >
      <ListRow className="gap-3 py-3">
        <HouseIcon aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />
        <span className={address === "" ? "type-body text-muted-foreground" : "type-body"}>
          {address === "" ? "Not set" : address}
        </span>
      </ListRow>
      {address === "" ? null : (
        <ListButtonRow
          tone="destructive"
          title="Remove home address"
          disabled={disabled}
          onClick={onRemove}
        />
      )}
    </ListSection>
  );
}
