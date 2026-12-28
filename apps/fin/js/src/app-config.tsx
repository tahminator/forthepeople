import { toast } from "sonner";

import type { AppConfig, DeletedAccount } from "@forthepeople/platform/lib/app-config";

import { TermsText } from "@/components/terms-text";
import { serverPaths } from "@/server-paths";

function announceDeletion({ unrevokedInstitutions }: DeletedAccount) {
  if (unrevokedInstitutions.length === 0) {
    toast.success("Your account was deleted");

    return;
  }

  toast.warning("Your account was deleted", {
    description: `Plaid didn’t confirm removing ${unrevokedInstitutions.join(", ")}. Remove them from your Plaid dashboard.`,
    duration: Number.POSITIVE_INFINITY,
    closeButton: true,
  });
}

export const appConfig: AppConfig = {
  name: "fin",
  tagline: "Your accounts and transactions in one place.",
  serverPaths,
  terms: <TermsText />,
  account: {
    erasedOnDelete: [
      "Every bank connection, disconnected at Plaid",
      "All accounts, balances and transactions",
      "Investment holdings and activity",
      "Budgets, alerts and notification devices",
      "Apps connected through MCP and their access",
      "Your Plaid and Alpaca keys",
    ],
    announceDeletion,
  },
};
