import type { AppConfig } from "@forthepeople/platform/lib/app-config";

import { TermsText } from "@/components/terms-text";
import { clearLocalData } from "@/lib/mail-cache";
import { serverPaths } from "@/server-paths";

export const appConfig: AppConfig = {
  name: "eml",
  tagline: "Every inbox you have, in one place.",
  serverPaths,
  terms: <TermsText />,
  account: {
    erasedOnDelete: [
      "Every mailbox you added, signed out of eml",
      "Everything eml keeps about your mail, including drafts saved in eml",
      "Notification devices",
    ],
    clearLocalData,
  },
};
