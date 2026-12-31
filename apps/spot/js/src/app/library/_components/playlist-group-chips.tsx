import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { playlistGroups } from "@/lib/playlist-filter";
import type { PlaylistGroup } from "@/lib/playlist-filter";

interface PlaylistGroupChipsProps {
  group: PlaylistGroup | null;
  onToggle: (group: PlaylistGroup) => void;
}

export function PlaylistGroupChips({ group, onToggle }: PlaylistGroupChipsProps) {
  return (
    <fieldset aria-label="Filters" className="m-0 flex min-w-0 flex-wrap gap-2 border-0 p-0">
      {playlistGroups.map(({ value, label }) => {
        const active = value === group;

        return (
          <Button
            key={value}
            size="sm"
            variant={active ? "default" : "outline"}
            aria-pressed={active}
            className={cn(
              "h-8 shrink-0 rounded-full px-3.5 type-subheadline",
              !active && "text-foreground",
            )}
            onClick={() => {
              onToggle(value);
            }}
          >
            {label}
          </Button>
        );
      })}
    </fieldset>
  );
}
