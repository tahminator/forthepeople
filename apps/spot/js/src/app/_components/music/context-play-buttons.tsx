import { PlayButtons } from "@/app/_components/music/collection-header";
import { playTracks } from "@/lib/player/play-tracks";
import { player } from "@/lib/player/player";
import type { SongList } from "@/lib/queries/song-lists";

interface ContextPlayButtonsProps {
  contextUri: string;
  list: SongList;
}

export function ContextPlayButtons({ contextUri, list }: ContextPlayButtonsProps) {
  return (
    <PlayButtons
      contextUri={contextUri}
      canPlay={!list.sorted || list.queue !== undefined}
      onPlay={() => {
        if (list.sorted) {
          playTracks((list.queue ?? []).map(({ track }) => track));
        } else {
          void player.play({ contextUri });
        }
      }}
    />
  );
}
