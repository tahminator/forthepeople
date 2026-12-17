import { HouseIcon } from "lucide-react";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";
import { FormError } from "@forthepeople/ui/components/form-error";
import { ListButtonRow } from "@forthepeople/ui/components/list-section";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { DialogClose, DialogFooter } from "@forthepeople/ui/components/ui/dialog";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formText } from "@forthepeople/ui/lib/form-data";

import { useUpdateTravelSettings } from "@/lib/queries/travel";

export function HomeAddressRow({ address }: { address: string }) {
  const update = useUpdateTravelSettings();

  return (
    <FormDialog
      trigger={
        <ListButtonRow
          leading={<HouseIcon aria-hidden="true" className="size-5 text-muted-foreground" />}
          title="Home"
          value={address === "" ? "Not set" : address}
          chevron
        />
      }
      title="Home address"
      description="Trips to your events start here."
      onOpenChange={() => {
        update.reset();
      }}
    >
      {(close) => (
        <form
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();

            const homeAddress = formText(new FormData(event.currentTarget), "homeAddress");

            update.mutate({ body: { homeAddress } }, { onSuccess: close });
          }}
        >
          <TextField
            label="Address"
            name="homeAddress"
            defaultValue={address}
            autoComplete="street-address"
            maxLength={300}
            placeholder="123 Main St, Brooklyn, NY"
          />
          {update.isError ? <FormError title="Couldn’t save" error={update.error} /> : null}
          <DialogFooter>
            <DialogClose asChild>
              <Button type="button" variant="outline">
                Cancel
              </Button>
            </DialogClose>
            <Button type="submit" disabled={update.isPending}>
              {update.isPending ? <Spinner /> : null}
              Save
            </Button>
          </DialogFooter>
        </form>
      )}
    </FormDialog>
  );
}
