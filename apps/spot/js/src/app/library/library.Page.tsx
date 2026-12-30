import { useSearchParams } from "react-router";

import { ListSection } from "@forthepeople/ui/components/list-section";
import { Page } from "@forthepeople/ui/components/page";

import { MediaRow } from "@/app/_components/music/media-row";
import { Segments } from "@/app/_components/music/segments";
import { AlbumList, ArtistList, PlaylistList } from "@/app/library/_components/library-lists";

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
      <ListSection label="Liked Songs">
        <MediaRow
          to="/library/songs"
          title="Liked Songs"
          subtitle="Every song you saved"
          artwork={null}
          kind="liked"
        />
      </ListSection>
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
