import type { ReactNode } from "react";

import { SearchField } from "@forthepeople/ui/components/search-field";
import { cn } from "@forthepeople/ui/lib/utils";

import { SongOrderSelect } from "@/app/_components/music/song-order-select";
import type { ListFilterControls } from "@/lib/hooks/use-list-filter";
import type { SongOrderOption } from "@/lib/song-list";

interface ListSearchProps {
  filter: ListFilterControls;
  label: string;
  orders?: readonly SongOrderOption[];
  children: ReactNode;
}

export function ListSearch({ filter, label, orders, children }: ListSearchProps) {
  return (
    <div
      className={cn(
        "flex scroll-mt-[calc(var(--safe-area-top)+4rem)] flex-col gap-6 has-[input:focus]:min-h-dvh",
        filter.text !== "" && "min-h-dvh",
      )}
      onFocus={({ target, currentTarget }) => {
        if (target instanceof HTMLInputElement) {
          currentTarget.scrollIntoView({ block: "start", behavior: "smooth" });
        }
      }}
    >
      <div className="flex items-center gap-2">
        <div className="min-w-0 flex-1">
          <SearchField
            committed={filter.text}
            onCommit={filter.setText}
            label={label}
            placeholder={label}
          />
        </div>
        {orders === undefined ? null : (
          <SongOrderSelect orders={orders} value={filter.order} onChange={filter.setOrder} />
        )}
      </div>
      {children}
    </div>
  );
}
