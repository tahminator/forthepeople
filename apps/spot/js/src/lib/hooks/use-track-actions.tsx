import {
  Disc3Icon,
  ExternalLinkIcon,
  HeartIcon,
  ListPlusIcon,
  ListStartIcon,
  UserRoundIcon,
} from "lucide-react";
import type { ReactNode } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { useAddToPlaylistDialog } from "@/lib/hooks/use-add-to-playlist";
import { player } from "@/lib/player/player";
import { useSaved, useSetSaved } from "@/lib/queries/library";
import type { Track } from "@/lib/spotify/models";

export interface TrackAction {
  key: string;
  label: string;
  icon: ReactNode;
  run: () => void;
}

async function queueTrack(track: Track) {
  if (await player.addToQueue(track)) {
    toast.success("Added to queue");
  }
}

export function useTrackActions(track: Track): TrackAction[] {
  const navigate = useNavigate();
  const addToPlaylist = useAddToPlaylistDialog();
  const saved = useSaved(track.id === null ? "" : track.uri).data;
  const setSaved = useSetSaved();
  const albumId = track.album?.id ?? null;
  const go = (path: string, title: string) => () => {
    void navigate(path, { state: { backLabel: "Back", title } });
  };

  if (track.id === null) {
    return [];
  }

  return [
    {
      key: "queue",
      label: "Add to queue",
      icon: <ListStartIcon />,
      run: () => {
        void queueTrack(track);
      },
    },
    {
      key: "playlist",
      label: "Add to playlist…",
      icon: <ListPlusIcon />,
      run: () => {
        addToPlaylist(track);
      },
    },
    {
      key: "like",
      label: saved === true ? "Remove from Liked Songs" : "Save to Liked Songs",
      icon: <HeartIcon className={saved === true ? "fill-current text-chart-5" : undefined} />,
      run: () => {
        setSaved.mutate({ uri: track.uri, saved: saved !== true });
      },
    },
    ...(albumId === null
      ? []
      : [
          {
            key: "album",
            label: "Go to album",
            icon: <Disc3Icon />,
            run: go(`/albums/${albumId}`, track.album?.name ?? "Album"),
          },
        ]),
    ...track.artists.slice(0, 3).flatMap(({ id, name }) =>
      id === null
        ? []
        : [
            {
              key: `artist-${id}`,
              label: track.artists.length === 1 ? "Go to artist" : `Go to ${name}`,
              icon: <UserRoundIcon />,
              run: go(`/artists/${id}`, name),
            },
          ],
    ),
    {
      key: "spotify",
      label: "Open in Spotify",
      icon: <ExternalLinkIcon />,
      run: () => {
        globalThis.open(`https://open.spotify.com/track/${track.id ?? ""}`, "_blank", "noopener");
      },
    },
  ];
}
