import type { LoggedPlay } from "@/lib/player/play-log";
import type { HistoryEntry } from "@/lib/spotify/catalog";
import { artistNames } from "@/lib/spotify/models";
import type { Playlist, Track } from "@/lib/spotify/models";

const likedSongsUri = /^spotify:user:[^:]+:collection$/u;

const mostSongs = 6;

export interface RecentPlay extends HistoryEntry {
  playlist: Playlist | null;
}

interface RecentLink {
  kind: "album" | "liked" | "playlist";
  key: string;
  name: string;
  subtitle: string;
  artwork: string | null;
}

interface RecentSong {
  kind: "track";
  key: string;
  track: Track;
}

export type RecentItem = RecentLink | RecentSong;

interface TimedItem {
  at: number;
  item: RecentItem;
}

const likedSongs: RecentItem = {
  key: "/library/songs",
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
  const { track, contextUri, playlist } = play;
  const { album, artists } = track;

  if (startedFromLikedSongs(play, log)) {
    return likedSongs;
  }

  if (contextUri === null) {
    return { kind: "track", key: track.uri, track };
  }

  if (playlist !== null) {
    return {
      kind: "playlist",
      key: `/playlists/${playlist.id}`,
      name: playlist.name,
      subtitle: playlist.ownerName,
      artwork: playlist.artwork.small,
    };
  }

  return album === null || album.id === null
    ? null
    : {
        kind: "album",
        key: `/albums/${album.id}`,
        name: album.name,
        subtitle: artistNames(artists),
        artwork: album.artwork.small,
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
  let songs = 0;

  for (const { item } of [...played, ...started].toSorted((left, right) => right.at - left.at)) {
    const isSong = item.kind === "track";

    if (!items.has(item.key) && (!isSong || songs < mostSongs)) {
      items.set(item.key, item);
      songs += isSong ? 1 : 0;
    }
  }

  return [...items.values()];
}
