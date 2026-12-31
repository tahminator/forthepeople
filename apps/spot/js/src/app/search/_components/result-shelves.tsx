import { Shelf, ShelfItem } from "@/app/_components/music/shelf";
import { SeeAllLink } from "@/app/search/_components/see-all-link";
import type { SearchResults } from "@/lib/spotify/catalog";
import { artistNames } from "@/lib/spotify/models";

interface ResultShelvesProps {
  text: string;
  results: Omit<SearchResults, "tracks">;
}

export function ResultShelves({
  text,
  results: { artists, albums, playlists },
}: ResultShelvesProps) {
  return (
    <>
      {artists.length === 0 ? null : (
        <Shelf header="Artists" action={<SeeAllLink kind="artists" text={text} />}>
          {artists.map(({ id, name, artwork }) => (
            <ShelfItem
              key={id}
              to={`/artists/${id}`}
              title={name}
              artwork={artwork.small}
              kind="artist"
            />
          ))}
        </Shelf>
      )}
      {albums.length === 0 ? null : (
        <Shelf header="Albums" action={<SeeAllLink kind="albums" text={text} />}>
          {albums.map(({ id, name, artwork, ...album }) => (
            <ShelfItem
              key={id}
              to={`/albums/${id}`}
              title={name}
              subtitle={artistNames(album.artists)}
              artwork={artwork.small}
              kind="album"
            />
          ))}
        </Shelf>
      )}
      {playlists.length === 0 ? null : (
        <Shelf header="Playlists" action={<SeeAllLink kind="playlists" text={text} />}>
          {playlists.map(({ id, name, artwork, ownerName }) => (
            <ShelfItem
              key={id}
              to={`/playlists/${id}`}
              title={name}
              subtitle={ownerName}
              artwork={artwork.small}
              kind="playlist"
            />
          ))}
        </Shelf>
      )}
    </>
  );
}
