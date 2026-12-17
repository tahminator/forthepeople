import { useId } from "react";
import type { ReactNode } from "react";

import { Label } from "@forthepeople/ui/components/ui/label";
import {
  Select,
  SelectContent,
  SelectTrigger,
  SelectValue,
} from "@forthepeople/ui/components/ui/select";

interface SelectFieldProps {
  label: string;
  name: string;
  defaultValue: string;
  onValueChange?: (value: string) => void;
  children: ReactNode;
}

export function SelectField({
  label,
  name,
  defaultValue,
  onValueChange,
  children,
}: SelectFieldProps) {
  const id = useId();

  return (
    <div className="flex flex-col gap-2">
      <Label htmlFor={id}>{label}</Label>
      <Select
        name={name}
        defaultValue={defaultValue}
        {...(onValueChange === undefined ? {} : { onValueChange })}
      >
        <SelectTrigger id={id}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>{children}</SelectContent>
      </Select>
    </div>
  );
}
