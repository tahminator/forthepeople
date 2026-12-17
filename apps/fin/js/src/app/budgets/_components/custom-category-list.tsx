import { PlusIcon } from "lucide-react";

import { ListButtonRow, ListSection } from "@forthepeople/ui/components/list-section";

import { EditCustomCategoryDialog } from "@/app/budgets/_components/edit-custom-category-dialog";
import { NewCustomCategoryDialog } from "@/app/budgets/_components/new-custom-category-dialog";
import { formatCategory } from "@/lib/format";
import { useCustomCategories } from "@/lib/queries/custom-categories";
import type { CustomCategory } from "@/lib/types/api";

function keywordSummary(category: CustomCategory): string {
  const keywords = category.keywords ?? [];
  const parent = `In ${formatCategory(category.parent)}`;

  if (keywords.length === 0) {
    return parent;
  }

  return `${parent} · ${keywords.join(", ")}`;
}

export function CustomCategoryList() {
  const categories = useCustomCategories();

  if (!categories.isSuccess) {
    return null;
  }

  return (
    <ListSection
      header="Your categories"
      footer="Categories you make sit inside a bank category and count toward its budget too."
    >
      {categories.data.map((category) => (
        <EditCustomCategoryDialog key={category.id} category={category}>
          <ListButtonRow title={category.name} subtitle={keywordSummary(category)} chevron />
        </EditCustomCategoryDialog>
      ))}
      <NewCustomCategoryDialog>
        <ListButtonRow
          tone="primary"
          leading={<PlusIcon aria-hidden className="size-5" />}
          title="New category"
        />
      </NewCustomCategoryDialog>
    </ListSection>
  );
}
