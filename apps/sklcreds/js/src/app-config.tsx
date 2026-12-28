import type { AppConfig } from "@forthepeople/platform/lib/app-config";

import { TermsText } from "@/components/terms-text";
import { serverPaths } from "@/server-paths";

export const appConfig: AppConfig = {
  name: "sklcreds",
  tagline: "Your school login, ready for your AI assistant.",
  serverPaths,
  terms: <TermsText />,
  account: {
    erasedOnDelete: [
      "Your saved school email, password and authenticator key",
      "Apps connected through MCP and their access",
    ],
  },
};
