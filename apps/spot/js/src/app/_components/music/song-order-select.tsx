import { ArrowUpDownIcon } from "lucide-react";

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
} from "@forthepeople/ui/components/ui/select";
import { cn } from "@forthepeople/ui/lib/utils";

import type { SongOrder, SongOrderOption } from "@/lib/song-list";

interface SongOrderSelectProps {
  orders: readonly SongOrderOption[];
  value: SongOrder;
  onChange: (value: SongOrder) => void;
}

export function SongOrderSelect({ orders, value, onChange }: SongOrderSelectProps) {
  const current = orders.find((order) => order.value === value)?.label ?? "";

  return (
    <Select value={value} onValueChange={onChange}>
      <SelectTrigger
        aria-label={`Sort: ${current}`}
        className={cn(
          "size-10 shrink-0 justify-center rounded-[14px] px-0 [&>svg]:size-5 [&>svg:last-child]:hidden",
          value === "original" ? "text-muted-foreground" : "bg-primary text-primary-foreground",
        )}
      >
        <ArrowUpDownIcon aria-hidden="true" />
      </SelectTrigger>
      <SelectContent align="end">
        {orders.map((order) => (
          <SelectItem key={order.value} value={order.value}>
            {order.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
