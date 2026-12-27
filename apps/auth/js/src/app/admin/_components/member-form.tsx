import { useId } from "react";

import { FormError } from "@forthepeople/ui/components/form-error";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Checkbox } from "@forthepeople/ui/components/ui/checkbox";
import { DialogClose, DialogFooter } from "@forthepeople/ui/components/ui/dialog";
import { Label } from "@forthepeople/ui/components/ui/label";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formText } from "@forthepeople/ui/lib/form-data";

import type { Me, Member, MemberBody } from "@/lib/types/api";

function CheckField({
  name,
  label,
  defaultChecked,
  disabled = false,
}: {
  name: string;
  label: string;
  defaultChecked: boolean;
  disabled?: boolean;
}) {
  const id = useId();

  return (
    <div className="flex items-center gap-3">
      <Checkbox id={id} name={name} defaultChecked={defaultChecked} disabled={disabled} />
      <Label htmlFor={id}>{label}</Label>
    </div>
  );
}

function AppAccessFields({ me, member }: { me: Me; member: Member | null }) {
  const others = member?.access.filter((access) => !me.manages.includes(access.app)) ?? [];

  return (
    <fieldset className="flex flex-col gap-3">
      <legend className="pb-2 type-subheadline font-semibold">Apps</legend>
      {me.manages.map((app) => {
        const access = member?.access.find((item) => item.app === app);

        return (
          <div key={app} className="flex items-center justify-between gap-4">
            <CheckField name={`access:${app}`} label={app} defaultChecked={access !== undefined} />
            <CheckField
              name={`admin:${app}`}
              label="Admin"
              defaultChecked={access?.isAdmin === true}
              disabled={member?.id === me.id && !me.isAdmin && access?.isAdmin === true}
            />
          </div>
        );
      })}
      {others.length === 0 ? null : (
        <p className="type-footnote text-muted-foreground">
          Also uses {others.map((access) => access.app).join(", ")}, which you don’t manage.
        </p>
      )}
      <p className="type-footnote text-muted-foreground">
        Admins of an app choose who can use it. Removing an app deletes everything it keeps about
        them.
      </p>
    </fieldset>
  );
}

function readBody(me: Me, member: Member | null, form: FormData): MemberBody {
  const access = me.manages
    .filter((app) => form.get(`access:${app}`) === "on")
    .map((app) => ({ app, isAdmin: form.get(`admin:${app}`) === "on" }));

  return {
    email:
      member !== null && (member.signedIn || !me.isAdmin) ? member.email : formText(form, "email"),
    isAdmin:
      me.isAdmin && member?.id !== me.id ? form.get("isAdmin") === "on" : member?.isAdmin === true,
    access,
  };
}

interface MemberFormProps {
  me: Me;
  member: Member | null;
  pending: boolean;
  error: unknown;
  submitLabel: string;
  onSubmit: (body: MemberBody) => void;
}

export function MemberForm({ me, member, pending, error, submitLabel, onSubmit }: MemberFormProps) {
  const emailLocked = member !== null && (member.signedIn || !me.isAdmin);

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();

        onSubmit(readBody(me, member, new FormData(event.currentTarget)));
      }}
    >
      <TextField
        label="Google account email"
        name="email"
        type="email"
        defaultValue={member?.email ?? ""}
        required
        disabled={emailLocked}
        autoComplete="off"
        hint={
          member?.signedIn === true
            ? "The email can’t change after they have signed in."
            : undefined
        }
      />
      {me.isAdmin ? (
        <div className="flex flex-col gap-2">
          <CheckField
            name="isAdmin"
            label="Global admin"
            defaultChecked={member?.isAdmin === true}
            disabled={member?.id === me.id}
          />
          <p className="type-footnote text-muted-foreground">
            {member?.id === me.id
              ? "You can’t remove your own admin access."
              : "Global admins manage everyone and are admins in every app they use."}
          </p>
        </div>
      ) : null}
      <AppAccessFields me={me} member={member} />
      {error === null ? null : <FormError title="Couldn’t save" error={error} />}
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
