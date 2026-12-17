import { useState } from "react";
import { useParams } from "react-router";

import { Composer } from "@/app/compose/_components/composer";
import { ComposerError, ComposerLoading } from "@/app/compose/_components/composer-state";
import { useDraft } from "@/lib/queries/drafts";

const freshMs = 10_000;

export function DraftPage() {
  const { draftId = "" } = useParams();
  const draft = useDraft(draftId);
  const [openedAt] = useState(() => Date.now());
  const justWritten = draft.dataUpdatedAt > openedAt - freshMs;

  if (draft.isPending || (!draft.isFetchedAfterMount && !justWritten && !draft.isError)) {
    return <ComposerLoading />;
  }

  if (draft.isError) {
    return (
      <ComposerError title="Couldn’t open this draft" error={draft.error} onRetry={draft.refetch} />
    );
  }

  return <Composer key={draft.data.id} draft={draft.data} />;
}
