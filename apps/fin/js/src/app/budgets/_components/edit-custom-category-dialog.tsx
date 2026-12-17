import type { ReactNode } from "react";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";

import { CustomCategoryForm } from "@/app/budgets/_components/custom-category-form";
import { DeleteCustomCategoryButton } from "@/app/budgets/_components/delete-custom-category-button";
import { formatCategory } from "@/lib/format";
import { useUpdateCustomCategory } from "@/lib/queries/custom-categories";
import type { CustomCategory } from "@/lib/types/api";

interface EditCustomCategoryDialogProps {
  category: CustomCategory;
  children: ReactNode;
}

export function EditCustomCategoryDialog({ category, children }: EditCustomCategoryDialogProps) {
  const update = useUpdateCustomCategory();

  return (
    <FormDialog
      trigger={children}
      title="Edit category"
      description={`${category.name} · in ${formatCategory(category.parent)}`}
      onOpenChange={() => {
        update.reset();
      }}
    >
      {(close) => (
        <CustomCategoryForm
          defaults={{ name: category.name, parent: category.parent, keywords: category.keywords }}
          pending={update.isPending}
          error={update.isError ? update.error : null}
          submitLabel="Save"
          secondaryAction={<DeleteCustomCategoryButton category={category} onDeleted={close} />}
          onSubmit={(body) => {
            update.mutate(
              { params: { path: { categoryId: category.id } }, body },
              { onSuccess: close },
            );
          }}
        />
      )}
    </FormDialog>
  );
}
