import { toast } from "sonner";

import { PanelPage } from "@forthepeople/ui/components/page";
import { SearchInput } from "@forthepeople/ui/components/search-field";
import { FormCardSkeleton } from "@forthepeople/ui/components/skeletons";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { AddressSuggestions } from "@/app/settings/home/_components/address-suggestions";
import { HomeAddressSection } from "@/app/settings/home/_components/home-address-section";
import { useAddressSearch } from "@/app/settings/home/_hooks/use-address-search";
import {
  usePlaceSuggestions,
  useTravelSettings,
  useUpdateTravelSettings,
} from "@/lib/queries/travel";
import type { TravelSettings } from "@/lib/types/api";

function HomeEditor({ settings }: { settings: TravelSettings }) {
  const search = useAddressSearch();
  const suggestions = usePlaceSuggestions(search.committed, settings.enabled);
  const update = useUpdateTravelSettings();

  const save = (homeAddress: string, done: string) => {
    update.mutate(
      { body: { homeAddress } },
      {
        onSuccess: () => {
          toast.success(done);
        },
        onError: (error) => {
          toast.error("Couldn’t save your home address", { description: errorMessage(error) });
        },
      },
    );
  };

  return (
    <>
      <HomeAddressSection
        address={settings.homeAddress}
        disabled={update.isPending}
        onRemove={() => {
          save("", "Home address removed");
        }}
      />
      <div className="px-4">
        <SearchInput
          label="Search for an address"
          placeholder={settings.homeAddress === "" ? "Search for your address" : "Change address"}
          value={search.value}
          onChange={search.setValue}
          onClear={search.clear}
        />
      </div>
      <AddressSuggestions
        typed={search.value}
        suggestions={suggestions.data?.items ?? []}
        disabled={update.isPending}
        onPick={(address) => {
          search.clear();
          save(address, "Home address saved");
        }}
      />
    </>
  );
}

export function HomePage() {
  const settings = useTravelSettings();

  return (
    <PanelPage
      title="Home"
      backLabel="Settings"
      backTo="/settings"
      query={settings}
      skeleton={<FormCardSkeleton />}
      errorTitle="Couldn’t load your home address"
    >
      {(loaded) => <HomeEditor settings={loaded} />}
    </PanelPage>
  );
}
