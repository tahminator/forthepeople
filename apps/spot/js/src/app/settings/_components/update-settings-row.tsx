import { DownloadIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { FormError } from "@forthepeople/ui/components/form-error";
import { ListButtonRow } from "@forthepeople/ui/components/list-section";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@forthepeople/ui/components/ui/alert-dialog";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import {
  useCheckForDesktopUpdate,
  useDesktopUpdate,
  useInstallDesktopUpdate,
} from "@/lib/queries/desktop-update";

export const updateSettingsTerms = ["update", "updates", "version", "upgrade", "desktop"];

const installFailed = new Error(
  "Check your connection. On a Mac, spot also has to be in your Applications folder.",
);

export function UpdateSettingsRow() {
  const [open, setOpen] = useState(false);
  const update = useDesktopUpdate().data;
  const check = useCheckForDesktopUpdate();
  const install = useInstallDesktopUpdate();
  const installing = install.isPending || update?.status === "installing";

  return (
    <>
      <ListButtonRow
        leading={
          <span className="flex size-10 items-center justify-center rounded-xl bg-primary/15 text-primary [&_svg]:size-5">
            <DownloadIcon />
          </span>
        }
        title="Check for updates"
        value={update?.status === "up_to_date" && !check.isPending ? "Up to date" : undefined}
        trailing={check.isPending ? <Spinner className="text-muted-foreground" /> : null}
        disabled={check.isPending}
        onClick={() => {
          check.mutate(undefined, {
            onSuccess: ({ status }) => {
              setOpen(status === "available" || status === "installing");
            },
            onError: (error) => {
              toast.error("Can’t check for updates", { description: errorMessage(error) });
            },
          });
        }}
      />
      <AlertDialog open={open} onOpenChange={setOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>New version available</AlertDialogTitle>
            <AlertDialogDescription>
              spot {update?.version} will download, then spot restarts.
            </AlertDialogDescription>
          </AlertDialogHeader>
          {update?.status === "install_failed" ? (
            <FormError title="Can’t update spot" error={installFailed} />
          ) : null}
          <AlertDialogFooter>
            <AlertDialogCancel disabled={installing}>Later</AlertDialogCancel>
            <AlertDialogAction
              disabled={installing}
              onClick={(event) => {
                event.preventDefault();
                install.mutate();
              }}
            >
              {installing ? <Spinner /> : null}
              {installing ? "Updating…" : "Update"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
