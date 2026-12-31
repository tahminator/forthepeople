import type { RouteObject } from "react-router";

import { ConnectedPage } from "@/app/_components/connect/connected-page";
import { HomePage } from "@/app/home.Page";
import { LibraryPage } from "@/app/library/library.Page";
import { SearchPage } from "@/app/search/search.Page";

export const musicRoutes: RouteObject[] = [
  { path: "/", Component: HomePage },
  { path: "/search", Component: SearchPage },
  { path: "/library", Component: LibraryPage },
  { path: "/connect", Component: ConnectedPage },
  {
    path: "/library/songs",
    lazy: async () => {
      const { LikedSongsPage } = await import("@/app/library/songs.Page");

      return { Component: LikedSongsPage };
    },
  },
  {
    path: "/playlists/:id",
    lazy: async () => {
      const { PlaylistPage } = await import("@/app/playlists/playlist.Page");

      return { Component: PlaylistPage };
    },
  },
  {
    path: "/albums/:id",
    lazy: async () => {
      const { AlbumPage } = await import("@/app/albums/album.Page");

      return { Component: AlbumPage };
    },
  },
  {
    path: "/artists/:id",
    lazy: async () => {
      const { ArtistPage } = await import("@/app/artists/artist.Page");

      return { Component: ArtistPage };
    },
  },
];
