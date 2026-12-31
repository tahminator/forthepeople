import type { QueryClient } from "@tanstack/react-query";

import { createQueryCache } from "@forthepeople/platform/lib/query-cache";

export const musicCache = createQueryCache({
  dbName: "spot-query-cache",
  kinds: {
    status: { path: "/api/spotify", limit: 1, label: "Spotify account" },
    playlists: { path: "/spotify/playlists", limit: 1, label: "Playlist lists" },
    savedTracks: { path: "/spotify/saved-tracks", limit: 1, label: "Liked songs" },
    likedSongs: { path: "/spotify/liked-songs", limit: 1, label: "Every liked song" },
    savedAlbums: { path: "/spotify/saved-albums", limit: 1, label: "Saved album lists" },
    followedArtists: { path: "/spotify/followed-artists", limit: 1, label: "Artist lists" },
    recent: { path: "/spotify/recent-plays", limit: 1, label: "Recently played" },
    topTracks: { path: "/spotify/top-tracks", limit: 1, label: "Top songs" },
    topArtists: { path: "/spotify/top-artists", limit: 1, label: "Top artists" },
  },
});

export function keepMusicInMemory(queryClient: QueryClient): void {
  for (const { path } of Object.values(musicCache.kinds)) {
    queryClient.setQueryDefaults(["get", path], { gcTime: Number.POSITIVE_INFINITY });
  }
}
