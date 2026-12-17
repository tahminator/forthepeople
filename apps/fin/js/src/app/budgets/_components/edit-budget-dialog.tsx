import type { ReactNode } from "react";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";

import { BudgetForm } from "@/app/budgets/_components/budget-form";
import { DeleteBudgetButton } from "@/app/budgets/_components/delete-budget-button";
import { formatAmountInput, formatBudgetName, formatPeriod } from "@/lib/format";
import { useUpdateBudget } from "@/lib/queries/budgets";
import type { Budget } from "@/lib/types/api";

interface EditBudgetDialogProps {
  budget: Budget;
  children: ReactNode;
  onDeleted?: () => void;
}

export function EditBudgetDialog({ budget, children, onDeleted }: EditBudgetDialogProps) {
  const update = useUpdateBudget();
  const name = formatBudgetName(budget);

  return (
    <FormDialog
      trigger={children}
      title="Edit budget"
      description={`${name} · ${formatPeriod(budget.period)}`}
      onOpenChange={() => {
        update.reset();
      }}
    >
      {(close) => (
        <BudgetForm
          defaults={{
            category: budget.category,
            customCategoryId: budget.customCategoryId,
            period: budget.period,
            amount: formatAmountInput(budget.amount),
            currency: budget.currency,
          }}
          pending={update.isPending}
          error={update.isError ? update.error : null}
          submitLabel="Save"
          secondaryAction={
            <DeleteBudgetButton
              budgetId={budget.id}
              name={name}
              onDeleted={() => {
                close();
                onDeleted?.();
              }}
            />
          }
          onSubmit={(body) => {
            update.mutate(
              { params: { path: { budgetId: budget.id } }, body },
              { onSuccess: close },
            );
          }}
        />
      )}
    </FormDialog>
  );
}
