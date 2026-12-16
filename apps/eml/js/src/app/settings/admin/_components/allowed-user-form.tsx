import { AdminAccessField } from "@/app/settings/admin/_components/admin-access-field";
import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Spinner } from "@/components/ui/spinner";
import { formText } from "@/lib/form-data";
import type { AllowedUserBody } from "@/lib/types/api";

interface AllowedUserFormProps {
  defaults: AllowedUserBody;
  emailLocked: boolean;
  adminLocked: boolean;
  pending: boolean;
  error: unknown;
  submitLabel: string;
  onSubmit: (body: AllowedUserBody) => void;
}

export function AllowedUserForm({
  defaults,
  emailLocked,
  adminLocked,
  pending,
  error,
  submitLabel,
  onSubmit,
}: AllowedUserFormProps) {
  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();

        const form = new FormData(event.currentTarget);

        onSubmit({
          email: emailLocked ? defaults.email : formText(form, "email"),
          isAdmin: adminLocked ? defaults.isAdmin : form.get("isAdmin") === "on",
        });
      }}
    >
      <TextField
        label="Google account email"
        name="email"
        type="email"
        defaultValue={defaults.email}
        required
        disabled={emailLocked}
        autoComplete="off"
        hint={emailLocked ? "The email can’t change after this user has signed in." : undefined}
      />
      <AdminAccessField defaultChecked={defaults.isAdmin} locked={adminLocked} />
      {error === null ? null : <FormError title="Couldn’t save this user" error={error} />}
      <DialogFooter>
        <DialogClose asChild>
          <Button type="button" variant="outline">
            Cancel
          </Button>
        </DialogClose>
        <Button type="submit" disabled={pending}>
          {pending ? <Spinner /> : null}
          {submitLabel}
        </Button>
      </DialogFooter>
    </form>
  );
}
