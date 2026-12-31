import type { LoggedPlay } from "@/lib/player/play-log";
import type { RecentPlay } from "@/lib/spotify/catalog";
import { artistNames } from "@/lib/spotify/models";

const likedSongsUri = /^spotify:user:[^:]+:collection$/u;

export interface RecentItem {
  path: string;
  name: string;
  subtitle: string;
  artwork: string | null;
  kind: "album" | "liked";
}

interface TimedItem {
  at: number;
  item: RecentItem;
}

const likedSongs: RecentItem = {
  path: "/library/songs",
  name: "Liked Songs",
  subtitle: "Playlist",
  artwork: null,
  kind: "liked",
};

function startedFromLikedSongs(
  { track, playedAt, contextUri }: RecentPlay,
  log: LoggedPlay[],
): boolean {
  if (contextUri !== null) {
    return likedSongsUri.test(contextUri);
  }

  return log.some(({ startedAt, likedUris }, index) => {
    const endedAt = log[index - 1]?.startedAt ?? Number.POSITIVE_INFINITY;

    return (
      startedAt <= playedAt &&
      endedAt > playedAt - track.durationMs &&
      likedUris.includes(track.uri)
    );
  });
}

function recentItem(play: RecentPlay, log: LoggedPlay[]): RecentItem | null {
  if (startedFromLikedSongs(play, log)) {
    return likedSongs;
  }

  const { album, artists } = play.track;

  return album === null || album.id === null
    ? null
    : {
        path: `/albums/${album.id}`,
        name: album.name,
        subtitle: artistNames(artists),
        artwork: album.artwork.small,
        kind: "album",
      };
}

export function recentItems(history: RecentPlay[], log: LoggedPlay[]): RecentItem[] {
  const played = history.flatMap((play): TimedItem[] => {
    const item = recentItem(play, log);

    return item === null ? [] : [{ at: play.playedAt, item }];
  });
  const started = log
    .filter(({ likedUris }) => likedUris.length > 0)
    .map(({ startedAt }): TimedItem => ({ at: startedAt, item: likedSongs }));
  const items = new Map<string, RecentItem>();

  for (const { item } of [...played, ...started].toSorted((left, right) => right.at - left.at)) {
    if (!items.has(item.path)) {
      items.set(item.path, item);
    }
  }

  return [...items.values()];
}
