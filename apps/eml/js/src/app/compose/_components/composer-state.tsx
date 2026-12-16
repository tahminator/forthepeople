import { ComposeHeader } from "@/app/compose/_components/compose-header";
import { useCloseComposer } from "@/app/compose/_hooks/use-close-composer";
import { ErrorState } from "@/components/error-state";
import { FormCardSkeleton } from "@/components/skeletons";
import { Button } from "@/components/ui/button";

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
  return (
    <>
      <ComposeHeader leading={<CloseButton />} />
      <div className="mx-auto w-full max-w-2xl px-4 pt-1">
        <FormCardSkeleton fields={3} />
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
  return (
    <>
      <ComposeHeader leading={<CloseButton />} />
      <div className="mx-auto w-full max-w-2xl px-4 pt-1">
        <ErrorState title={title} error={error} onRetry={onRetry} />
      </div>
    </>
  );
}
