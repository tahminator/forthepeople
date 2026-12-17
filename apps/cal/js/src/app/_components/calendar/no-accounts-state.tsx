import { CalendarPlusIcon } from "lucide-react";
import { Link } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Button } from "@forthepeople/ui/components/ui/button";

export function NoAccountsState() {
  return (
    <EmptyState
      icon={<CalendarPlusIcon />}
      title="No Google accounts yet"
      description="Connect a Google account to see and edit your calendars."
      action={
        <Button asChild>
          <Link to="/settings/accounts/new">Add account</Link>
        </Button>
      }
    />
  );
}
