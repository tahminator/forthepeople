import { PanelPage } from "@forthepeople/ui/components/page";
import { FormCardSkeleton } from "@forthepeople/ui/components/skeletons";

import { GettingAroundSection } from "@/app/settings/places/_components/getting-around-section";
import { HomeSection } from "@/app/settings/places/_components/home-section";
import { useTravelSettings } from "@/lib/queries/travel";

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
      {(loaded) => (
        <>
          <HomeSection key={loaded.homeAddress} settings={loaded} />
          <GettingAroundSection settings={loaded} />
        </>
      )}
    </PanelPage>
  );
}
