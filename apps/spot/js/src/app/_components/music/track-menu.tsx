import { EllipsisIcon } from "lucide-react";
import { useState } from "react";
import type { ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuTrigger,
} from "@forthepeople/ui/components/ui/context-menu";
import { Popover, PopoverContent, PopoverTrigger } from "@forthepeople/ui/components/ui/popover";

import { useTrackActions } from "@/lib/hooks/use-track-actions";
import type { Track } from "@/lib/spotify/models";

function MenuButtons({ track, onDone }: { track: Track; onDone: () => void }) {
  const actions = useTrackActions(track);

  return actions.map(({ key, label, icon, run }) => (
    <button
      key={key}
      type="button"
      className="flex min-h-11 items-center gap-3 rounded-xl px-3 text-left type-body outline-none focus-visible:bg-accent active:bg-fill [&_svg]:size-5 [&_svg]:shrink-0"
      onClick={() => {
        onDone();
        run();
      }}
    >
      {icon}
      <span className="truncate">{label}</span>
    </button>
  ));
}

export function TrackMenuButton({ track }: { track: Track }) {
  const [open, setOpen] = useState(false);

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="ghost"
          size="icon-lg"
          className="rounded-full text-muted-foreground"
          aria-label={`More for ${track.name}`}
        >
          <EllipsisIcon />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-64 gap-0 p-1.5">
        <MenuButtons
          track={track}
          onDone={() => {
            setOpen(false);
          }}
        />
      </PopoverContent>
    </Popover>
  );
}

function MenuItems({ track }: { track: Track }) {
  const actions = useTrackActions(track);

  return actions.map(({ key, label, icon, run }) => (
    <ContextMenuItem key={key} onSelect={run}>
      {icon}
      {label}
    </ContextMenuItem>
  ));
}

export function TrackContextMenu({ track, children }: { track: Track; children: ReactNode }) {
  return (
    <ContextMenu>
      <ContextMenuTrigger mouseOnly asChild>
        {children}
      </ContextMenuTrigger>
      <ContextMenuContent>
        <MenuItems track={track} />
      </ContextMenuContent>
    </ContextMenu>
  );
}
