import { useSearchParams } from "react-router";

import { playlistGroups } from "@/lib/playlist-filter";
import type { PlaylistGroup } from "@/lib/playlist-filter";

export function usePlaylistFilter() {
  const [searchParams, setSearchParams] = useSearchParams();
  const text = (searchParams.get("q") ?? "").trim();
  const group = playlistGroups.find(({ value }) => value === searchParams.get("by"))?.value ?? null;

  const change = (name: string, value: string) => {
    setSearchParams(
      (current) => {
        const next = new URLSearchParams(current);

        if (value === "") {
          next.delete(name);
        } else {
          next.set(name, value);
        }

        return next;
      },
      { replace: true, preventScrollReset: true },
    );
  };

  return {
    text,
    group,
    setText: (value: string) => {
      change("q", value.trim());
    },
    toggleGroup: (value: PlaylistGroup) => {
      change("by", value === group ? "" : value);
    },
  };
}
