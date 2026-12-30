import { Fragment } from "react";
import { Link } from "react-router";

import { Artwork } from "@/app/_components/music/artwork";
import { LikeButton } from "@/app/_components/music/like-button";
import { TrackMenuButton } from "@/app/_components/music/track-menu";
import { DevicePicker } from "@/app/_components/player/device-picker";
import { SeekBar } from "@/app/_components/player/seek-bar";
import {
  PlayPauseButton,
  RepeatButton,
  ShuffleButton,
  SkipButton,
} from "@/app/_components/player/transport";
import { VolumeBar } from "@/app/_components/player/volume-bar";
import type { ArtistRef, Track } from "@/lib/spotify/models";

const linkClass =
  "rounded-md outline-none hover:text-foreground focus-visible:ring-4 focus-visible:ring-ring/35";

function ArtistLinks({ artists }: { artists: ArtistRef[] }) {
  return artists.map(({ id, name }, index) => (
    <Fragment key={id ?? name}>
      {index === 0 ? null : ", "}
      {id === null ? (
        name
      ) : (
        <Link
          to={`/artists/${id}`}
          state={{ backLabel: "Now playing", title: name }}
          className={linkClass}
        >
          {name}
        </Link>
      )}
    </Fragment>
  ));
}

function SongTitle({ track }: { track: Track }) {
  const albumId = track.album?.id ?? null;

  return (
    <div className="flex items-center gap-1">
      <div className="min-w-0 flex-1">
        <h1 className="truncate type-title2 font-bold">
          {albumId === null ? (
            track.name
          ) : (
            <Link
              to={`/albums/${albumId}`}
              state={{ backLabel: "Now playing", title: track.album?.name ?? "Album" }}
              className={linkClass}
            >
              {track.name}
            </Link>
          )}
        </h1>
        <p className="truncate type-body text-muted-foreground">
          <ArtistLinks artists={track.artists} />
        </p>
      </div>
      {track.id === null ? null : <LikeButton uri={track.uri} noun="song" />}
      <TrackMenuButton track={track} />
    </div>
  );
}

export function NowPlaying({ track }: { track: Track }) {
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-6">
      <Artwork
        src={track.album?.artwork.large ?? null}
        kind="track"
        className="mx-auto aspect-square w-full max-w-[min(100%,48dvh)] rounded-[26px] shadow-[0_16px_48px_rgba(0,0,0,0.22)]"
      />
      <SongTitle track={track} />
      <SeekBar />
      <div className="flex items-center justify-between">
        <ShuffleButton />
        <SkipButton direction="previous" className="size-14 [&_svg]:size-8" />
        <PlayPauseButton className="size-18 bg-foreground text-background hover:bg-foreground/90 hover:text-background [&_svg]:size-8" />
        <SkipButton direction="next" className="size-14 [&_svg]:size-8" />
        <RepeatButton />
      </div>
      <VolumeBar />
      <div className="flex justify-center">
        <DevicePicker />
      </div>
    </div>
  );
}
