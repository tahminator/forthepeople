import type { Plugin } from "vite";

import { defineAppConfig } from "@forthepeople/config/vite";

import { serverPaths } from "./src/server-paths.ts";

function embedDevRewrite(): Plugin {
  return {
    name: "cal-embed-dev-rewrite",
    configureServer(server) {
      server.middlewares.use((req, _res, next) => {
        if (req.url !== undefined && req.url.split("?")[0] === "/embed/event") {
          const query = req.url.includes("?") ? `?${req.url.split("?")[1] ?? ""}` : "";

          req.url = `/embed.html${query}`;
        }

        next();
      });
    },
  };
}

export default defineAppConfig({
  root: import.meta.dirname,
  name: "cal",
  description: "Calendar for the people",
  apiPort: 8081,
  serverPaths,
  devPort: 5174,
  plugins: [embedDevRewrite()],
  entries: ["embed"],
});
