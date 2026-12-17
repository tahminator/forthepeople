import { CheckIcon } from "lucide-react";
import { toast } from "sonner";

import type { AppConfig, DeletedAccount } from "@forthepeople/platform/lib/app-config";
import type { AllowedUser } from "@forthepeople/platform/lib/types/api";
import { Badge } from "@forthepeople/ui/components/ui/badge";
import { formText } from "@forthepeople/ui/lib/form-data";

import { ConnectionsLinkedField } from "@/components/connections-linked-field";
import { TermsText } from "@/components/terms-text";
import { connectionLimit } from "@/lib/connection-limit";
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

function UserBadges({ user }: { user: AllowedUser }) {
  return (
    <>
      {user.plaidConfigured ? (
        <Badge variant="secondary">
          <CheckIcon />
          Plaid
        </Badge>
      ) : null}
      {user.alpacaConfigured ? (
        <Badge variant="secondary">
          <CheckIcon />
          Alpaca
        </Badge>
      ) : null}
      <Badge variant={user.connectionsLinked >= connectionLimit ? "destructive" : "outline"}>
        {user.connectionsLinked} of {connectionLimit} connections
      </Badge>
    </>
  );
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
  apps: { mcpReads: "your finances" },
  consent: {
    readScope: "fin:read",
    readTitle: "Read your accounts, balances and transactions",
    optionalScopes: [
      {
        scope: "fin:sync",
        title: "Refresh data from your connected banks",
        subtitle: "At most once per bank every few minutes",
        short: "refresh",
        defaultAllowed: true,
      },
      {
        scope: "fin:write",
        title: "Edit categories, budgets and subscriptions",
        subtitle: "Change a transaction’s category, create or edit budgets, mark subscriptions",
        short: "edit",
        defaultAllowed: true,
      },
    ],
    limits: (allowed) =>
      allowed.includes("fin:write")
        ? "It cannot connect, reconnect or remove banks, or delete anything in fin."
        : "It cannot connect, reconnect or remove banks, and it cannot change anything in fin.",
    dataNotice: "Your data will be sent to this app and the AI model it uses.",
  },
  admin: {
    addUserHint:
      "They can sign in with this Google account and then add their own Plaid and Alpaca keys.",
    deleteUserWarning:
      "They lose access to fin, and all of their banks, transactions and connected apps are removed. This can’t be undone.",
    userBadges: (user) => <UserBadges user={user} />,
    editFields: {
      render: (user) => <ConnectionsLinkedField defaultValue={user.connectionsLinked} />,
      read: (form) => ({ connectionsLinked: Number(formText(form, "connectionsLinked")) }),
    },
  },
};
