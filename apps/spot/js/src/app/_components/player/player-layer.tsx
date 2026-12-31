import { useRef } from "react";
import type { ReactNode } from "react";

import { MiniPlayer } from "@/app/_components/player/mini-player";
import { PlayerSheet } from "@/app/_components/player/player-sheet";
import { useDragSheet } from "@/lib/hooks/use-drag-sheet";
import { usePlayerConnection } from "@/lib/hooks/use-player";
import { usePlayerShortcuts } from "@/lib/hooks/use-player-shortcuts";
import { useTaskbar } from "@/lib/hooks/use-taskbar";

interface PlayerLayerProps {
  mini: "aboveTabs" | "atBottom" | "hidden";
  children: ReactNode;
}

export function PlayerLayer({ mini, children }: PlayerLayerProps) {
  const dockRef = useRef<HTMLElement>(null);
  const sheet = useDragSheet(() => dockRef.current?.getBoundingClientRect().top ?? null);

  usePlayerConnection();
  usePlayerShortcuts();
  useTaskbar();

  return (
    <>
      <div className="contents" inert={sheet.open}>
        {children}
        {mini === "hidden" ? null : (
          <MiniPlayer dockRef={dockRef} sheet={sheet} aboveTabs={mini === "aboveTabs"} />
        )}
      </div>
      <PlayerSheet sheet={sheet} />
    </>
  );
}
