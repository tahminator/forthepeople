import { useSearchParams } from "react-router";

import { Page } from "@forthepeople/ui/components/page";

import { Segments } from "@/app/_components/music/segments";
import { AlbumList, ArtistList } from "@/app/library/_components/library-lists";
import { PlaylistList } from "@/app/library/_components/playlist-list";

const kinds = [
  { value: "playlists", label: "Playlists" },
  { value: "albums", label: "Albums" },
  { value: "artists", label: "Artists" },
] as const;

const lists = { playlists: PlaylistList, albums: AlbumList, artists: ArtistList };

export function LibraryPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const kind = (kinds.find(({ value }) => value === searchParams.get("show")) ?? kinds[0]).value;
  const List = lists[kind];

  return (
    <Page title="Library">
      <Segments
        label="Show"
        options={kinds}
        value={kind}
        onChange={(value) => {
          setSearchParams({ show: value }, { replace: true, preventScrollReset: true });
        }}
      />
      <List />
    </Page>
  );
}
