import { useQuery } from "@tanstack/react-query";

import { getLyrics } from "@/lib/lyrics/lrclib";
import { spotifyKeys } from "@/lib/queries/keys";
import type { Track } from "@/lib/spotify/models";

const lyricsStaleMs = 60 * 60_000;

export function useLyrics(track: Track) {
  return useQuery({
    queryKey: spotifyKeys.lyrics(track.uri),
    queryFn: ({ signal }) => getLyrics(track, signal),
    staleTime: lyricsStaleMs,
    gcTime: lyricsStaleMs,
  });
}
