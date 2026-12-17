import { AlertCircleIcon } from "lucide-react";
import { useSearchParams } from "react-router";

import { PanelPage } from "@forthepeople/ui/components/page";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";
import { Alert, AlertDescription, AlertTitle } from "@forthepeople/ui/components/ui/alert";

import { CalContent } from "@/app/settings/cal/_components/cal-content";
import { useCalStatus } from "@/lib/queries/cal";

export function CalPage() {
  const [searchParams] = useSearchParams();
  const status = useCalStatus();
  const connected = searchParams.get("connected") === "1";
  const error = searchParams.get("error");

  return (
    <PanelPage
      title="cal"
      backLabel="Settings"
      backTo="/settings"
      query={status}
      skeleton={<DetailListSkeleton />}
      errorTitle="Couldn’t load cal status"
    >
      {(data) => (
        <div className="flex flex-col gap-6 pb-8">
          {error === null ? null : (
            <Alert variant="destructive" className="rounded-2xl">
              <AlertCircleIcon className="size-4" />
              <AlertTitle>Couldn’t connect to cal</AlertTitle>
              <AlertDescription>Authorization didn’t finish ({error}). Try again.</AlertDescription>
            </Alert>
          )}
          {connected ? (
            <div className="rounded-2xl bg-primary/10 px-4 py-3 type-subheadline text-primary">
              Connected to cal.
            </div>
          ) : null}
          <CalContent status={data} />
        </div>
      )}
    </PanelPage>
  );
}
