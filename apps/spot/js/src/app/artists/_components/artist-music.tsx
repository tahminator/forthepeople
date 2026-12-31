import { ListSearch } from "@/app/_components/music/list-search";
import { ArtistAlbums } from "@/app/artists/_components/artist-albums";
import { ArtistResults } from "@/app/artists/_components/artist-results";
import { LikedSongsRow } from "@/app/artists/_components/liked-songs-row";
import { useListFilter } from "@/lib/hooks/use-list-filter";
import type { Artist } from "@/lib/spotify/models";

export function ArtistMusic({ artist }: { artist: Artist }) {
  const filter = useListFilter();

  return (
    <ListSearch filter={filter} label={`Search ${artist.name}`}>
      {filter.text === "" ? (
        <>
          <LikedSongsRow artist={artist} />
          <ArtistAlbums id={artist.id} />
        </>
      ) : (
        <ArtistResults artist={artist} text={filter.text} />
      )}
    </ListSearch>
  );
}
