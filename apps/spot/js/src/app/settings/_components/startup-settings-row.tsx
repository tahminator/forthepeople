import { PowerIcon } from "lucide-react";
import { toast } from "sonner";

import { ListLabelRow } from "@forthepeople/ui/components/list-section";
import { Switch } from "@forthepeople/ui/components/ui/switch";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useDesktopStartup, useSetDesktopStartup } from "@/lib/queries/desktop-startup";

export const startupSettingsTerms = ["launch", "startup", "start", "login", "open", "desktop"];

export function StartupSettingsRow() {
  const startup = useDesktopStartup().data;
  const change = useSetDesktopStartup();
  const enabled = change.isPending ? change.variables : startup?.enabled === true;

  return (
    <ListLabelRow
      leading={
        <span className="flex size-10 items-center justify-center rounded-xl bg-success/15 text-success [&_svg]:size-5">
          <PowerIcon />
        </span>
      }
      title="Launch at startup"
      trailing={
        <Switch
          aria-label="Launch at startup"
          checked={enabled}
          disabled={change.isPending}
          onCheckedChange={(checked) => {
            change.mutate(checked, {
              onError: (error) => {
                toast.error("Can’t change launch at startup", { description: errorMessage(error) });
              },
            });
          }}
        />
      }
    />
  );
}
