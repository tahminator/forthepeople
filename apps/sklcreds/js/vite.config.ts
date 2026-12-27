import { defineAppConfig } from "@forthepeople/config/vite";

import { serverPaths } from "./src/server-paths.ts";

export default defineAppConfig({
  root: import.meta.dirname,
  name: "sklcreds",
  description: "School logins for your AI assistant",
  apiPort: 8082,
  serverPaths,
  devPort: 5175,
});
