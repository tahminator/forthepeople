import { useNavigate } from "react-router";

import { Button } from "@forthepeople/ui/components/ui/button";

import { EditBudgetDialog } from "@/app/budgets/_components/edit-budget-dialog";
import type { Budget } from "@/lib/types/api";

export function EditBudgetButton({ budget }: { budget: Budget }) {
  const navigate = useNavigate();

  return (
    <EditBudgetDialog
      budget={budget}
      onDeleted={() => {
        void navigate("/budgets", { replace: true });
      }}
    >
      <Button variant="ghost" className="h-11 rounded-full glass-sm px-4 text-primary">
        Edit
      </Button>
    </EditBudgetDialog>
  );
}
