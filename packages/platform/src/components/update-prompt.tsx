import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useAppUpdate } from "@forthepeople/platform/lib/hooks/use-app-update";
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

export function UpdatePrompt() {
  const { name } = useAppConfig();
  const { needRefresh, dismiss, reload } = useAppUpdate();

  return (
    <AlertDialog
      open={needRefresh}
      onOpenChange={(open) => {
        if (!open) {
          dismiss();
        }
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>New version available</AlertDialogTitle>
          <AlertDialogDescription>
            Reload {name} to start using the latest version.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Later</AlertDialogCancel>
          <AlertDialogAction
            onClick={(event) => {
              event.preventDefault();
              reload();
            }}
          >
            Reload
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
