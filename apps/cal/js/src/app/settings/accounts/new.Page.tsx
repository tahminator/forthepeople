import { AlertCircleIcon, CalendarPlusIcon } from "lucide-react";
import { useSearchParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Alert, AlertDescription, AlertTitle } from "@forthepeople/ui/components/ui/alert";
import { Button } from "@forthepeople/ui/components/ui/button";

const errorMessages: Partial<Record<string, string>> = {
  scopes: "Google Calendar permissions are needed so cal can sync and edit your calendars.",
  admin_policy: "Your Google Workspace admin blocks cal. Ask them to allow it.",
  unverified: "Google hasn’t verified this email address yet.",
  limit: "You’ve reached the maximum number of connected accounts.",
  failed: "Google sign-in didn’t finish. Try again.",
  not_allowed: "This account couldn’t be connected.",
};

export function AddAccountPage() {
  const [searchParams] = useSearchParams();
  const error = searchParams.get("error");
  const message =
    error === null ? null : (errorMessages[error] ?? "Google sign-in didn’t finish. Try again.");

  return (
    <DetailPanel title="Add Google account" backLabel="Settings" backTo="/settings">
      {message === null ? null : (
        <Alert variant="destructive" className="rounded-2xl">
          <AlertCircleIcon className="size-4" />
          <AlertTitle>Couldn’t add account</AlertTitle>
          <AlertDescription>{message}</AlertDescription>
        </Alert>
      )}
      <ListSection
        header="Connect"
        footer="cal syncs the past 90 days and next year of events, and can add or edit events on calendars you own."
      >
        <ListRow className="flex-col items-stretch gap-4 py-4">
          <div className="flex items-start gap-3">
            <div className="flex size-10 shrink-0 items-center justify-center rounded-2xl bg-primary/15 text-primary">
              <CalendarPlusIcon className="size-5" />
            </div>
            <div className="min-w-0 flex-1">
              <div className="type-headline">Google Calendar</div>
              <p className="type-subheadline text-muted-foreground">
                Personal Gmail and Google Workspace accounts are both supported.
              </p>
            </div>
          </div>
          <Button
            onClick={() => {
              globalThis.location.assign("/accounts/google/start");
            }}
          >
            Continue with Google
          </Button>
        </ListRow>
      </ListSection>
    </DetailPanel>
  );
}
