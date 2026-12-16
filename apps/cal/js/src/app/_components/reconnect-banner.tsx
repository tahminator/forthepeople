import { AlertTriangleIcon } from "lucide-react";
import { Link } from "react-router";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import type { Account } from "@/lib/types/api";

export function ReconnectBanner({ account }: { account: Account }) {
  return (
    <Alert variant="destructive" className="rounded-2xl">
      <AlertTriangleIcon className="size-4" />
      <AlertTitle>Reconnect {account.displayName ?? account.email}</AlertTitle>
      <AlertDescription className="flex items-center justify-between gap-2">
        <span>{account.lastError ?? "Google needs you to sign in again to keep syncing."}</span>
        <Button size="sm" variant="outline" asChild>
          <Link to={`/settings/accounts/${account.id}`}>Reconnect</Link>
        </Button>
      </AlertDescription>
    </Alert>
  );
}
