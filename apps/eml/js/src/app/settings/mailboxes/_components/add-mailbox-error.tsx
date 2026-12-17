import { CircleAlertIcon } from "lucide-react";

import { Alert, AlertDescription, AlertTitle } from "@forthepeople/ui/components/ui/alert";

const reasonMessages: Partial<Record<string, string>> = {
  denied: "Google sign-in was cancelled.",
  admin_policy:
    "Your Workspace admin blocks eml. Ask them to allow it, or add this mailbox as a custom domain if IMAP is allowed.",
  scopes: "Allow eml to read, send and draft mail to add this mailbox.",
  limit: "You can connect up to 10 mailboxes. Remove one to add another.",
  unverified: "Google hasn’t verified this address. Verify it with Google, then try again.",
  exists:
    "This address is already connected another way. Remove that mailbox first, then add it again.",
  not_found: "We couldn’t find that mailbox anymore. Try adding it again.",
  unavailable:
    "Google temporarily rejected or rate-limited the connection. Wait a moment and try again.",
};

const fallbackMessage = "Something went wrong while connecting to Google. Try again.";

export function AddMailboxError({ reason }: { reason: string }) {
  return (
    <Alert variant="destructive" className="bg-destructive/10">
      <CircleAlertIcon />
      <AlertTitle>Couldn’t add this mailbox</AlertTitle>
      <AlertDescription>{reasonMessages[reason] ?? fallbackMessage}</AlertDescription>
    </Alert>
  );
}
