import { defineAppConfig } from "@forthepeople/config/vite";

import { serverPaths } from "./src/server-paths.ts";

export default defineAppConfig({
  root: import.meta.dirname,
  name: "eml",
  description: "Email for the people",
  apiPort: 8080,
  serverPaths,
});
