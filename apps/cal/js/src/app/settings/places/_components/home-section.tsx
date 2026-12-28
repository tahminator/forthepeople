import { ListButtonRow, ListRow, ListSection } from "@forthepeople/ui/components/list-section";

import { HomeAddressField } from "@/components/home-address-field";
import { useSaveHomeAddress } from "@/lib/hooks/use-save-home-address";
import type { TravelSettings } from "@/lib/types/api";

export function HomeSection({ settings }: { settings: TravelSettings }) {
  const { save, saving } = useSaveHomeAddress(settings.homeAddress);

  return (
    <ListSection header="Home" footer="Leave times and directions to your events start here.">
      <ListRow className="min-h-12 py-1.5">
        <HomeAddressField settings={settings} />
      </ListRow>
      {settings.homeAddress === "" ? null : (
        <ListButtonRow
          tone="destructive"
          title="Remove home address"
          disabled={saving}
          onClick={() => {
            save("");
          }}
        />
      )}
    </ListSection>
  );
}
