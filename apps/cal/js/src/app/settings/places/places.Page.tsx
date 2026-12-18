import { HouseIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { ListButtonRow, ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { PanelPage } from "@forthepeople/ui/components/page";
import { FormCardSkeleton } from "@forthepeople/ui/components/skeletons";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { AddressField } from "@/components/address-field";
import { useTravelSettings, useUpdateTravelSettings } from "@/lib/queries/travel";
import type { TravelSettings } from "@/lib/types/api";

function HomeSection({ settings }: { settings: TravelSettings }) {
  const [draft, setDraft] = useState(settings.homeAddress);
  const update = useUpdateTravelSettings();

  const save = (homeAddress: string) => {
    const next = homeAddress.trim();

    if (next === settings.homeAddress) {
      return;
    }

    update.mutate(
      { body: { homeAddress: next } },
      {
        onSuccess: () => {
          toast.success(next === "" ? "Home address removed" : "Home address saved");
        },
        onError: (error) => {
          toast.error("Couldn’t save your home address", { description: errorMessage(error) });
        },
      },
    );
  };

  return (
    <ListSection header="Home" footer="Leave times and directions to your events start here.">
      <ListRow className="min-h-12 py-1.5">
        <AddressField
          label="Home address"
          name="homeAddress"
          placeholder="Add your home address"
          value={draft}
          suggest={settings.enabled}
          leading={
            <HouseIcon aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />
          }
          onChange={setDraft}
          onCommit={save}
        />
      </ListRow>
      {settings.homeAddress === "" ? null : (
        <ListButtonRow
          tone="destructive"
          title="Remove home address"
          disabled={update.isPending}
          onClick={() => {
            setDraft("");
            save("");
          }}
        />
      )}
    </ListSection>
  );
}

export function PlacesPage() {
  const settings = useTravelSettings();

  return (
    <PanelPage
      title="Places"
      backLabel="Settings"
      backTo="/settings"
      query={settings}
      skeleton={<FormCardSkeleton />}
      errorTitle="Couldn’t load your places"
    >
      {(loaded) => <HomeSection key={loaded.homeAddress} settings={loaded} />}
    </PanelPage>
  );
}
