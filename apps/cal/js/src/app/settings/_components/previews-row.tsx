import { toast } from "sonner";

import { SwitchRow } from "@/app/settings/_components/switch-row";
import { errorMessage } from "@/lib/errors";
import {
  useNotificationSettings,
  useUpdateNotificationSettings,
} from "@/lib/queries/notifications";

export function PreviewsRow({ enabled }: { enabled: boolean }) {
  const settings = useNotificationSettings();
  const update = useUpdateNotificationSettings();

  return (
    <SwitchRow
      title="Show previews"
      checked={settings.data?.showPreviews ?? true}
      disabled={!enabled || settings.data === undefined}
      onCheckedChange={(checked) => {
        update.mutate(
          { body: { showPreviews: checked } },
          {
            onError: (error) => {
              toast.error("Couldn’t update previews", { description: errorMessage(error) });
            },
          },
        );
      }}
    />
  );
}
