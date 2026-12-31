import type { RouteObject } from "react-router";

import { ConnectedPage } from "@/app/_components/connect/connected-page";
import { AlbumPage } from "@/app/albums/album.Page";
import { ArtistPage } from "@/app/artists/artist.Page";
import { ArtistSongsPage } from "@/app/artists/songs.Page";
import { HomePage } from "@/app/home.Page";
import { LibraryPage } from "@/app/library/library.Page";
import { LikedSongsPage } from "@/app/library/songs.Page";
import { PlaylistPage } from "@/app/playlists/playlist.Page";
import { searchRoutes } from "@/app/search/search-routes";

export const musicRoutes: RouteObject[] = [
  { path: "/", Component: HomePage },
  ...searchRoutes,
  { path: "/library", Component: LibraryPage },
  { path: "/connect", Component: ConnectedPage },
  {
    path: "/library/songs",
    Component: LikedSongsPage,
  },
  {
    path: "/playlists/:id",
    Component: PlaylistPage,
  },
  {
    path: "/albums/:id",
    Component: AlbumPage,
  },
  {
    path: "/artists/:id",
    Component: ArtistPage,
  },
  {
    path: "/artists/:id/songs",
    Component: ArtistSongsPage,
  },
];
