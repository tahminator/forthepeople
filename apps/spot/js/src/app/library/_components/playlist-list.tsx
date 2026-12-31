import { SearchField } from "@forthepeople/ui/components/search-field";

import { FilteredPlaylists } from "@/app/library/_components/filtered-playlists";
import { PlaylistGroupChips } from "@/app/library/_components/playlist-group-chips";
import { usePlaylistFilter } from "@/app/library/_hooks/use-playlist-filter";

export function PlaylistList() {
  const { text, group, setText, toggleGroup } = usePlaylistFilter();

  return (
    <>
      <SearchField
        committed={text}
        onCommit={setText}
        label="Search your playlists"
        placeholder="Search your playlists"
      />
      <PlaylistGroupChips group={group} onToggle={toggleGroup} />
      <FilteredPlaylists text={text} group={group} />
    </>
  );
}
