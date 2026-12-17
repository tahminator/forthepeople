import { toast } from "sonner";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { formatCategory } from "@/lib/format";
import { useDeleteCustomCategory } from "@/lib/queries/custom-categories";
import type { CustomCategory } from "@/lib/types/api";

interface DeleteCustomCategoryButtonProps {
  category: CustomCategory;
  onDeleted: () => void;
}

export function DeleteCustomCategoryButton({
  category,
  onDeleted,
}: DeleteCustomCategoryButtonProps) {
  const remove = useDeleteCustomCategory();

  return (
    <ConfirmActionButton
      label="Delete"
      className="sm:mr-auto"
      pending={remove.isPending}
      title={`Delete ${category.name}?`}
      description={`Its budgets are deleted too. Its transactions go back to their bank category, usually ${formatCategory(category.parent)}.`}
      confirmLabel="Delete"
      onConfirm={() => {
        remove.mutate(
          { params: { path: { categoryId: category.id } } },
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
