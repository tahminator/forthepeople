import { ErrorState } from "@forthepeople/ui/components/error-state";
import { ComposeSkeleton } from "@forthepeople/ui/components/skeletons";
import { Button } from "@forthepeople/ui/components/ui/button";

import { ComposeHeader } from "@/app/compose/_components/compose-header";
import { useCloseComposer } from "@/app/compose/_hooks/use-close-composer";

function CloseButton() {
  const close = useCloseComposer();

  return (
    <Button
      variant="ghost"
      className="h-11 rounded-full glass-sm px-4 text-primary"
      onClick={close}
    >
      Cancel
    </Button>
  );
}

export function ComposerLoading() {
  const close = useCloseComposer();

  return (
    <>
      <ComposeHeader leading={<CloseButton />} onDismiss={close} />
      <div className="mx-auto w-full max-w-2xl px-4 pt-1">
        <ComposeSkeleton />
      </div>
    </>
  );
}

export function ComposerError({
  title,
  error,
  onRetry,
}: {
  title: string;
  error: unknown;
  onRetry: () => Promise<unknown>;
}) {
  const close = useCloseComposer();

  return (
    <>
      <ComposeHeader leading={<CloseButton />} onDismiss={close} />
      <div className="mx-auto w-full max-w-2xl px-4 pt-1">
        <ErrorState title={title} error={error} onRetry={onRetry} />
      </div>
    </>
  );
}
