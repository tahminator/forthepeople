import type { ReactNode } from "react";

import { AdminAccessField } from "@forthepeople/platform/components/admin/admin-access-field";
import type { AllowedUserBody } from "@forthepeople/platform/lib/types/api";
import { FormError } from "@forthepeople/ui/components/form-error";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { DialogClose, DialogFooter } from "@forthepeople/ui/components/ui/dialog";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formText } from "@forthepeople/ui/lib/form-data";

interface AllowedUserFormProps {
  children?: ReactNode;
  defaults: AllowedUserBody;
  emailLocked: boolean;
  adminLocked: boolean;
  pending: boolean;
  error: unknown;
  submitLabel: string;
  onSubmit: (body: AllowedUserBody, form: FormData) => void;
}

export function AllowedUserForm({
  children,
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

        onSubmit(
          {
            email: emailLocked ? defaults.email : formText(form, "email"),
            isAdmin: adminLocked ? defaults.isAdmin : form.get("isAdmin") === "on",
          },
          form,
        );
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
      {children}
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
