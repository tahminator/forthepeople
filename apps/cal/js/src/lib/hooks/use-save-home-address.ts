import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useUpdateTravelSettings } from "@/lib/queries/travel";

export function useSaveHomeAddress(current: string) {
  const update = useUpdateTravelSettings();

  return {
    saving: update.isPending,
    save: (value: string) => {
      const homeAddress = value.trim();

      if (homeAddress === current) {
        return;
      }

      update.mutate(
        { body: { homeAddress } },
        {
          onSuccess: () => {
            toast.success(homeAddress === "" ? "Home address removed" : "Home address saved");
          },
          onError: (error) => {
            toast.error("Couldn’t save your home address", { description: errorMessage(error) });
          },
        },
      );
    },
  };
}
