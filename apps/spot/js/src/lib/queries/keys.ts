const root = "get";

export const spotifyKeys = {
  playlists: [root, "/spotify/playlists", {}],
  playlist: (id: string) => [root, "/spotify/playlist", { id }],
  playlistTracks: (id: string) => [root, "/spotify/playlist-tracks", { id }],
  savedTracks: [root, "/spotify/saved-tracks", {}],
  likedSongs: [root, "/spotify/liked-songs", {}],
  savedAlbums: [root, "/spotify/saved-albums", {}],
  followedArtists: [root, "/spotify/followed-artists", {}],
  album: (id: string) => [root, "/spotify/album", { id }],
  albumTracks: (id: string) => [root, "/spotify/album-tracks", { id }],
  artist: (id: string) => [root, "/spotify/artist", { id }],
  artistAlbums: (id: string) => [root, "/spotify/artist-albums", { id }],
  recent: [root, "/spotify/recent-plays", {}],
  topTracks: [root, "/spotify/top-tracks", {}],
  topArtists: [root, "/spotify/top-artists", {}],
  search: (type: string, text: string) => [root, "/spotify/search", { type, text }],
  searchAll: (text: string) => [root, "/spotify/search-all", { text }],
  saved: (uri: string) => [root, "/spotify/saved", { uri }],
  devices: [root, "/spotify/devices", {}],
  queue: [root, "/spotify/queue", {}],
  lyrics: (uri: string) => [root, "/spotify/lyrics", { uri }],
} as const;
