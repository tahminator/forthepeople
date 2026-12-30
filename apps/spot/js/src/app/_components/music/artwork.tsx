import { Disc3Icon, HeartIcon, ListMusicIcon, MusicIcon, UserRoundIcon } from "lucide-react";

import { cn } from "@forthepeople/ui/lib/utils";

const icons = {
  album: Disc3Icon,
  artist: UserRoundIcon,
  liked: HeartIcon,
  playlist: ListMusicIcon,
  track: MusicIcon,
};

interface ArtworkProps {
  src: string | null;
  kind: keyof typeof icons;
  className?: string;
}

export function Artwork({ src, kind, className }: ArtworkProps) {
  const Icon = icons[kind];

  return (
    <span
      className={cn(
        "relative flex shrink-0 items-center justify-center overflow-hidden bg-fill text-muted-foreground",
        kind === "artist" ? "rounded-full" : "rounded-[8px]",
        kind === "liked" && "bg-primary/15 text-primary",
        className,
      )}
    >
      <Icon className="size-2/5" aria-hidden="true" />
      {src === null ? null : (
        <img
          key={src}
          src={src}
          alt=""
          crossOrigin="anonymous"
          loading="lazy"
          decoding="async"
          draggable={false}
          className="absolute inset-0 size-full object-cover"
        />
      )}
    </span>
  );
}
