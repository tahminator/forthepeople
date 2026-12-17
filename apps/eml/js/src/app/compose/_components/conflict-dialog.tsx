import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@forthepeople/ui/components/ui/alert-dialog";

interface ConflictDialogProps {
  open: boolean;
  onKeepMine: () => void;
  onLoadTheirs: () => void;
}

export function ConflictDialog({ open, onKeepMine, onLoadTheirs }: ConflictDialogProps) {
  return (
    <AlertDialog open={open}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>This draft changed on another device</AlertDialogTitle>
          <AlertDialogDescription>
            Keep your version to overwrite it, or load the other version and lose your latest edits.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogAction variant="outline" onClick={onLoadTheirs}>
            Load theirs
          </AlertDialogAction>
          <AlertDialogAction onClick={onKeepMine}>Keep mine</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
