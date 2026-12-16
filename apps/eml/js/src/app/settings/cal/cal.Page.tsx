import { AlertCircleIcon } from "lucide-react";
import { useSearchParams } from "react-router";

import { CalContent } from "@/app/settings/cal/_components/cal-content";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { DetailListSkeleton } from "@/components/skeletons";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { useCalStatus } from "@/lib/queries/cal";

function CalPageBody() {
  const [searchParams] = useSearchParams();
  const status = useCalStatus();
  const connected = searchParams.get("connected") === "1";
  const error = searchParams.get("error");

  if (status.isPending) {
    return <DetailListSkeleton />;
  }

  if (status.isError) {
    return (
      <ErrorState title="Couldn’t load cal status" error={status.error} onRetry={status.refetch} />
    );
  }

  return (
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
      <CalContent status={status.data} />
    </div>
  );
}

export function CalPage() {
  return (
    <DetailPanel title="cal" backLabel="Settings" backTo="/settings">
      <CalPageBody />
    </DetailPanel>
  );
}
