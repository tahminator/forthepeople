import { textMatches } from "@/lib/search-results";
import type { Playlist } from "@/lib/spotify/models";

export const playlistGroups = [
  { value: "you", label: "By you" },
  { value: "others", label: "By others" },
  { value: "shared", label: "Collaborative" },
] as const;

export type PlaylistGroup = (typeof playlistGroups)[number]["value"];

export interface PlaylistFilter {
  text: string;
  group: PlaylistGroup | null;
}

const inGroup: Record<PlaylistGroup, (playlist: Playlist, userId: string | undefined) => boolean> =
  {
    you: ({ ownerId }, userId) => ownerId === userId,
    others: ({ ownerId }, userId) => ownerId !== userId,
    shared: ({ collaborative }) => collaborative,
  };

export function filterPlaylists(
  playlists: Playlist[],
  { text, group }: PlaylistFilter,
  userId: string | undefined,
): Playlist[] {
  return playlists.filter(
    (playlist) =>
      (group === null || inGroup[group](playlist, userId)) &&
      textMatches(`${playlist.name} ${playlist.ownerName}`, text),
  );
}
