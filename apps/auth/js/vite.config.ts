import { defineAppConfig } from "@forthepeople/config/vite";

import { serverPaths } from "./src/server-paths.ts";

export default defineAppConfig({
  root: import.meta.dirname,
  name: "auth",
  description: "One sign-in for every forthepeople app",
  apiPort: 8083,
  serverPaths,
  devPort: 5176,
  pwa: false,
});
