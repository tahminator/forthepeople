import { PlayIcon, ShuffleIcon } from "lucide-react";
import type { ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { Artwork } from "@/app/_components/music/artwork";
import { player } from "@/lib/player/player";

interface CollectionHeaderProps {
  title: string;
  subtitle: ReactNode;
  details?: string;
  artwork: string | null;
  kind: "album" | "artist" | "liked" | "playlist";
  action?: ReactNode;
  children?: ReactNode;
}

export function CollectionHeader({
  title,
  subtitle,
  details,
  artwork,
  kind,
  action,
  children,
}: CollectionHeaderProps) {
  return (
    <header className="flex flex-col items-center gap-4 text-center">
      <Artwork
        src={artwork}
        kind={kind}
        className={
          kind === "artist"
            ? "size-48 shadow-[0_12px_40px_rgba(0,0,0,0.18)]"
            : "size-56 rounded-[22px] shadow-[0_12px_40px_rgba(0,0,0,0.18)]"
        }
      />
      <div className="flex w-full items-center gap-2">
        {action === undefined ? null : <span className="size-11 shrink-0" aria-hidden="true" />}
        <div className="min-w-0 flex-1">
          <h1 className="type-title2 font-bold text-balance">{title}</h1>
          <div className="type-body text-muted-foreground">{subtitle}</div>
          {details === undefined ? null : (
            <p className="type-footnote text-muted-foreground">{details}</p>
          )}
        </div>
        {action}
      </div>
      {children}
    </header>
  );
}

interface PlayButtonsProps {
  onPlay: () => void;
  onShuffle?: () => void;
  contextUri?: string;
  canPlay?: boolean;
  canShuffle?: boolean;
}

export function PlayButtons({
  onPlay,
  onShuffle,
  contextUri,
  canPlay = true,
  canShuffle = true,
}: PlayButtonsProps) {
  const shuffle =
    contextUri === undefined
      ? onShuffle
      : () => {
          void player.shuffleContext(contextUri);
        };

  return (
    <div className="flex w-full max-w-sm gap-3">
      <Button size="lg" className="flex-1" disabled={!canPlay} onClick={onPlay}>
        <PlayIcon className="fill-current" />
        Play
      </Button>
      {shuffle === undefined ? null : (
        <Button
          size="lg"
          variant="secondary"
          className="flex-1"
          disabled={!canShuffle}
          onClick={shuffle}
        >
          <ShuffleIcon />
          Shuffle
        </Button>
      )}
    </div>
  );
}

export function CollectionHeaderSkeleton() {
  return (
    <div className="flex flex-col items-center gap-4">
      <Skeleton className="size-56 rounded-[22px]" />
      <Skeleton className="h-7 w-44" />
      <Skeleton className="h-5 w-28" />
      <div className="flex w-full max-w-sm gap-3">
        <Skeleton className="h-12 flex-1 rounded-full" />
        <Skeleton className="h-12 flex-1 rounded-full" />
      </div>
    </div>
  );
}
