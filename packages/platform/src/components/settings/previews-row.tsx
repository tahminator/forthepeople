import { toast } from "sonner";

import { SwitchRow } from "@forthepeople/platform/components/settings/switch-row";
import { errorMessage } from "@forthepeople/ui/lib/errors";

interface PreviewsRowProps {
  enabled: boolean;
  checked: boolean;
  loading: boolean;
  onUpdate: (showPreviews: boolean) => Promise<unknown>;
}

export function PreviewsRow({ enabled, checked, loading, onUpdate }: PreviewsRowProps) {
  const update = async (showPreviews: boolean) => {
    try {
      await onUpdate(showPreviews);
    } catch (error) {
      toast.error("Couldn’t update previews", { description: errorMessage(error) });
    }
  };

  return (
    <SwitchRow
      title="Show previews"
      checked={checked}
      disabled={!enabled || loading}
      onCheckedChange={(next) => {
        void update(next);
      }}
    />
  );
}
