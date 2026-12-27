import { registerAppServiceWorker } from "@forthepeople/platform/sw";

import { serverPaths } from "@/server-paths";

registerAppServiceWorker({ serverPaths });
