import type { ReactNode } from "react";

import {
  Select,
  SelectContent,
  SelectTrigger,
  SelectValue,
} from "@forthepeople/ui/components/ui/select";

interface InlineSelectProps {
  id: string;
  name: string;
  value: string;
  onValueChange: (value: string) => void;
  children: ReactNode;
}

export function InlineSelect({ id, name, value, onValueChange, children }: InlineSelectProps) {
  return (
    <Select name={name} value={value} onValueChange={onValueChange}>
      <SelectTrigger
        id={id}
        className="h-8 w-auto max-w-[55%] shrink-0 rounded-lg bg-fill pr-1.5 pl-2.5"
      >
        <SelectValue />
      </SelectTrigger>
      <SelectContent>{children}</SelectContent>
    </Select>
  );
}
