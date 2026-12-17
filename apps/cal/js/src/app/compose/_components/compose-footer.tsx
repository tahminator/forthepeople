import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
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

export function ComposeFooter({
  editing,
  deleting,
  onDelete,
}: {
  editing: boolean;
  deleting: boolean;
  onDelete: () => void;
}) {
  const label = editing ? "Discard changes" : "Discard event";

  return (
    <ListSection>
      <ListRow className="p-0">
        <AlertDialog>
          <AlertDialogTrigger asChild>
            <button
              type="button"
              disabled={deleting}
              className="flex min-h-12 w-full items-center justify-center px-4 type-body text-destructive outline-none active:bg-fill disabled:opacity-40"
            >
              {label}
            </button>
          </AlertDialogTrigger>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>{`${label}?`}</AlertDialogTitle>
              <AlertDialogDescription>
                {editing
                  ? "The event stays as it was. Your edits are deleted."
                  : "This draft is deleted permanently."}
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel>Keep editing</AlertDialogCancel>
              <AlertDialogAction variant="destructive" onClick={onDelete}>
                Discard
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </ListRow>
    </ListSection>
  );
}
