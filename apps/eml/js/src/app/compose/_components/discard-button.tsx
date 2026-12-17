import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@forthepeople/ui/components/ui/alert-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";

interface DiscardButtonProps {
  confirm: boolean;
  onKeep: () => void;
  onDiscard: () => void;
}

const buttonClass = "h-11 rounded-full glass-sm px-4 text-primary";

export function DiscardButton({ confirm, onKeep, onDiscard }: DiscardButtonProps) {
  if (!confirm) {
    return (
      <Button variant="ghost" className={buttonClass} onClick={onDiscard}>
        Cancel
      </Button>
    );
  }

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button variant="ghost" className={buttonClass}>
          Cancel
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Keep this draft?</AlertDialogTitle>
          <AlertDialogDescription>
            Keep it to finish later from Drafts, or delete it for good.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel onClick={onKeep}>Keep</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={onDiscard}>
            Delete
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
