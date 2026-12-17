import { PlusIcon } from "lucide-react";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";

import { BudgetForm } from "@/app/budgets/_components/budget-form";
import { useCreateBudget } from "@/lib/queries/budgets";

export function AddBudgetDialog({ size = "icon" }: { size?: "icon" | "default" }) {
  const create = useCreateBudget();

  return (
    <FormDialog
      trigger={
        <Button size={size} aria-label="Add budget">
          <PlusIcon />
          {size === "default" && "Add budget"}
        </Button>
      }
      title="Add budget"
      description="fin alerts you once per period when spending goes over this amount."
      onOpenChange={() => {
        create.reset();
      }}
    >
      {(close) => (
        <BudgetForm
          defaults={{ category: null, period: "monthly", amount: "", currency: "USD" }}
          pending={create.isPending}
          error={create.isError ? create.error : null}
          submitLabel="Add budget"
          onSubmit={(body) => {
            create.mutate({ body }, { onSuccess: close });
          }}
        />
      )}
    </FormDialog>
  );
}
