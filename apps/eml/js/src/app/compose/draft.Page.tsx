import { useParams } from "react-router";

import { Composer } from "@/app/compose/_components/composer";
import { ComposerError, ComposerLoading } from "@/app/compose/_components/composer-state";
import { useDraft } from "@/lib/queries/drafts";

export function DraftPage() {
  const { draftId = "" } = useParams();
  const draft = useDraft(draftId);

  if (draft.isPending) {
    return <ComposerLoading />;
  }

  if (draft.isError) {
    return (
      <ComposerError title="Couldn’t open this draft" error={draft.error} onRetry={draft.refetch} />
    );
  }

  return <Composer key={draft.data.id} draft={draft.data} />;
}
