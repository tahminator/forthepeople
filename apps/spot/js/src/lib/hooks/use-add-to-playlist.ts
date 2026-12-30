import { createContext, useContext } from "react";

import type { Track } from "@/lib/spotify/models";

export const AddToPlaylistContext = createContext<(track: Track) => void>(() => {});

export function useAddToPlaylistDialog() {
  return useContext(AddToPlaylistContext);
}
