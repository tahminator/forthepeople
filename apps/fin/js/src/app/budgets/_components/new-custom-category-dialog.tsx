import type { ReactNode } from "react";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";

import { CustomCategoryForm } from "@/app/budgets/_components/custom-category-form";
import { useCreateCustomCategory } from "@/lib/queries/custom-categories";
import type { CustomCategory } from "@/lib/types/api";

interface NewCustomCategoryDialogProps {
  children: ReactNode;
  onCreated?: (category: CustomCategory) => void;
}

export function NewCustomCategoryDialog({ children, onCreated }: NewCustomCategoryDialogProps) {
  const create = useCreateCustomCategory();

  return (
    <FormDialog
      trigger={children}
      title="New category"
      description="Your own category inside a bank category. Its spending counts toward both."
      onOpenChange={() => {
        create.reset();
      }}
    >
      {(close) => (
        <CustomCategoryForm
          defaults={{ name: "", parent: "OTHER", keywords: [] }}
          pending={create.isPending}
          error={create.isError ? create.error : null}
          submitLabel="Create"
          onSubmit={(body) => {
            create.mutate(
              { body },
              {
                onSuccess: (category) => {
                  close();
                  onCreated?.(category);
                },
              },
            );
          }}
        />
      )}
    </FormDialog>
  );
}
