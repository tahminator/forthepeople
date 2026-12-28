import type { AppConfig } from "@forthepeople/platform/lib/app-config";

import { TermsText } from "@/components/terms-text";
import { clearLocalData } from "@/lib/event-cache";
import { serverPaths } from "@/server-paths";

export const appConfig: AppConfig = {
  name: "cal",
  tagline: "Every calendar you have, in one place.",
  serverPaths,
  terms: <TermsText />,
  account: {
    erasedOnDelete: [
      "Every Google account you added, signed out of cal",
      "Everything cal keeps about your calendars, including event drafts saved in cal",
      "Notification devices",
    ],
    clearLocalData,
  },
};
