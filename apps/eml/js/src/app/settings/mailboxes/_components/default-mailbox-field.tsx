import { useId } from "react";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Switch } from "@forthepeople/ui/components/ui/switch";

export function DefaultMailboxField({ isDefault }: { isDefault: boolean }) {
  const id = useId();

  return (
    <ListSection
      footer={
        isDefault
          ? "This is your default mailbox. Make another one the default to change it."
          : "eml opens and sends from your default mailbox first."
      }
    >
      <ListRow>
        <label htmlFor={id} className="min-w-0 flex-1">
          <ListRowLabel title="Use as default" />
        </label>
        <Switch id={id} name="isDefault" defaultChecked={isDefault} disabled={isDefault} />
      </ListRow>
    </ListSection>
  );
}
