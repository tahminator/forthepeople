import { useId } from "react";
import { toast } from "sonner";

import { useDisablePush, useEnablePush } from "@forthepeople/platform/lib/queries/push";
import { Label } from "@forthepeople/ui/components/ui/label";
import { Switch } from "@forthepeople/ui/components/ui/switch";
import { errorMessage } from "@forthepeople/ui/lib/errors";

export function AlertsSwitch({ on }: { on: boolean }) {
  const id = useId();
  const enable = useEnablePush();
  const disable = useDisablePush();

  return (
    <div className="flex items-center justify-between gap-4">
      <Label htmlFor={id} className="type-body">
        Notify me when I go over a budget
      </Label>
      <Switch
        id={id}
        checked={on}
        disabled={enable.isPending || disable.isPending}
        onCheckedChange={(checked) => {
          const mutation = checked ? enable : disable;

          mutation.mutate(undefined, {
            onError: (error) => {
              toast.error(checked ? "Couldn’t turn on alerts" : "Couldn’t turn off alerts", {
                description: errorMessage(error),
              });
            },
          });
        }}
      />
    </div>
  );
}
