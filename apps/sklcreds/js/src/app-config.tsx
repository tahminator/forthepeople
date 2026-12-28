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
  apps: { mcpReads: "your school login" },
  consent: {
    readScope: "sklcreds:read",
    readTitle: "See your school email, password and current authenticator code",
    optionalScopes: [],
    limits: () => "It can only read your saved login. It cannot change or delete it.",
    dataNotice:
      "Your school password and authenticator codes will be sent to this app and the AI model it uses. Only connect assistants you trust to sign in as you.",
  },
};
