import { useId } from "react";

import { ListRow } from "@forthepeople/ui/components/list-section";
import { Label } from "@forthepeople/ui/components/ui/label";
import { Switch } from "@forthepeople/ui/components/ui/switch";

export const plainRowClassName = "not-first:before:left-4";

interface SwitchRowProps {
  title: string;
  checked: boolean;
  disabled: boolean;
  onCheckedChange: (checked: boolean) => void;
}

export function SwitchRow({ title, checked, disabled, onCheckedChange }: SwitchRowProps) {
  const id = useId();

  return (
    <ListRow className={plainRowClassName}>
      <Label htmlFor={id} className="flex-1 type-body">
        {title}
      </Label>
      <Switch id={id} checked={checked} disabled={disabled} onCheckedChange={onCheckedChange} />
    </ListRow>
  );
}
