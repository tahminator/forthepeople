import { defineAppConfig } from "@forthepeople/config/vite";

import { serverPaths } from "./src/server-paths.ts";

export default defineAppConfig({
  root: import.meta.dirname,
  name: "spot",
  description: "Your Spotify, on your phone and your Mac",
  apiPort: 8083,
  serverPaths,
  devPort: 5176,
  entries: ["spotify-player"],
});
