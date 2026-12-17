import { CacheableResponsePlugin } from "workbox-cacheable-response";
import { ExpirationPlugin } from "workbox-expiration";
import { Route } from "workbox-routing";
import { CacheFirst } from "workbox-strategies";

import { registerAppServiceWorker } from "@forthepeople/platform/sw";

import { serverPaths } from "@/server-paths";

const mapTileMaxAgeSeconds = 30 * 24 * 60 * 60;

const mapTiles = new CacheFirst({
  cacheName: "map-tiles",
  plugins: [
    new ExpirationPlugin({ maxAgeSeconds: mapTileMaxAgeSeconds, maxEntries: 500 }),
    new CacheableResponsePlugin({ statuses: [0, 200] }),
  ],
});

registerAppServiceWorker({
  serverPaths,
  extraRoutes: [new Route(({ url }) => url.hostname === "tiles.openfreemap.org", mapTiles)],
});
