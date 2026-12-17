import { defineAppConfig } from "@forthepeople/config/vite";

import { serverPaths } from "./src/server-paths.ts";

export default defineAppConfig({
  root: import.meta.dirname,
  name: "fin",
  description: "Personal finance tracker",
  apiPort: 8080,
  serverPaths,
});
