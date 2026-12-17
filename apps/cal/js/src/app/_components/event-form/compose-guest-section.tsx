import { useState } from "react";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Switch } from "@forthepeople/ui/components/ui/switch";

import { GuestField } from "@/components/guest-field";
import type { DraftFormState } from "@/lib/draft-fields";

export function ComposeGuestSection({
  form,
  optionalOnly = false,
  onChange,
}: {
  form: DraftFormState;
  optionalOnly?: boolean;
  onChange: (next: DraftFormState) => void;
}) {
  const [showOptional, setShowOptional] = useState(optionalOnly || form.optionalGuests.length > 0);
  const hasGuests = form.requiredGuests.length > 0 || form.optionalGuests.length > 0;

  return (
    <ListSection header={optionalOnly ? undefined : "Guests"}>
      {optionalOnly ? null : (
        <GuestField
          label="Guests"
          guests={form.requiredGuests}
          onChange={(requiredGuests) => {
            onChange({ ...form, requiredGuests });
          }}
          action={
            showOptional ? null : (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={() => {
                  setShowOptional(true);
                }}
              >
                Optional
              </Button>
            )
          }
        />
      )}
      {showOptional ? (
        <GuestField
          label="Optional"
          guests={form.optionalGuests}
          onChange={(optionalGuests) => {
            onChange({ ...form, optionalGuests });
          }}
        />
      ) : null}
      {hasGuests ? (
        <>
          <ListRow className="justify-between py-2.5">
            <span className="type-body">Guests can see guest list</span>
            <Switch
              checked={form.guestsCanSeeOtherGuests}
              onCheckedChange={(guestsCanSeeOtherGuests) => {
                onChange({ ...form, guestsCanSeeOtherGuests });
              }}
            />
          </ListRow>
          <ListRow className="justify-between py-2.5">
            <span className="type-body">Send updates to guests</span>
            <Switch
              checked={form.sendUpdates}
              onCheckedChange={(sendUpdates) => {
                onChange({ ...form, sendUpdates });
              }}
            />
          </ListRow>
        </>
      ) : null}
    </ListSection>
  );
}
