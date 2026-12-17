import { CircleCheckIcon, MailQuestionIcon } from "lucide-react";
import { Link } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Alert, AlertTitle } from "@forthepeople/ui/components/ui/alert";
import { Button } from "@forthepeople/ui/components/ui/button";

export function MailboxAddedAlert() {
  return (
    <Alert className="*:[svg]:text-success">
      <CircleCheckIcon />
      <AlertTitle>Mailbox added</AlertTitle>
    </Alert>
  );
}

export function MailboxNotFound() {
  return (
    <EmptyState
      icon={<MailQuestionIcon />}
      title="Mailbox not found"
      description="It may have been removed."
      action={
        <Button asChild variant="outline">
          <Link to="/settings" replace>
            Back to Settings
          </Link>
        </Button>
      }
    />
  );
}
