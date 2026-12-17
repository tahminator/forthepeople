import { toast } from "sonner";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useDeleteBudget } from "@/lib/queries/budgets";

interface DeleteBudgetButtonProps {
  budgetId: string;
  name: string;
  onDeleted: () => void;
}

export function DeleteBudgetButton({ budgetId, name, onDeleted }: DeleteBudgetButtonProps) {
  const remove = useDeleteBudget();

  return (
    <ConfirmActionButton
      label="Delete"
      className="sm:mr-auto"
      pending={remove.isPending}
      title={`Delete the ${name} budget?`}
      description="Its progress and alerts are removed. Your transactions aren’t affected."
      confirmLabel="Delete"
      onConfirm={() => {
        remove.mutate(
          { params: { path: { budgetId } } },
          {
            onSuccess: onDeleted,
            onError: (error) => {
              toast.error(errorMessage(error));
            },
          },
        );
      }}
    />
  );
}
