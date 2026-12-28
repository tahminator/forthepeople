import { HouseIcon } from "lucide-react";
import { useState } from "react";

import { AddressField } from "@/components/address-field";
import { useSaveHomeAddress } from "@/lib/hooks/use-save-home-address";
import type { TravelSettings } from "@/lib/types/api";

export function HomeAddressField({
  settings,
  className = "",
}: {
  settings: TravelSettings;
  className?: string;
}) {
  const [draft, setDraft] = useState(settings.homeAddress);
  const { save } = useSaveHomeAddress(settings.homeAddress);

  return (
    <AddressField
      label="Home address"
      name="homeAddress"
      placeholder="Add your home address"
      value={draft}
      suggest={settings.enabled}
      leading={<HouseIcon aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />}
      className={className}
      onChange={setDraft}
      onCommit={save}
    />
  );
}
