import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";

interface ComposeSaveButtonProps {
  label: string;
  saving: boolean;
  autoSaving: boolean;
  disabled: boolean;
  onSave: () => void;
}

export function ComposeSaveButton({
  label,
  saving,
  autoSaving,
  disabled,
  onSave,
}: ComposeSaveButtonProps) {
  return (
    <div className="flex items-center gap-2">
      {autoSaving ? (
        <span className="type-caption1 text-muted-foreground" aria-live="polite">
          Saving draft…
        </span>
      ) : null}
      <Button
        className="h-11 rounded-full px-5"
        disabled={disabled || saving || autoSaving}
        onClick={onSave}
      >
        {saving ? <Spinner /> : null}
        {label}
      </Button>
    </div>
  );
}
