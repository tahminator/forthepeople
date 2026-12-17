import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { RadioGroup, RadioGroupItem } from "@forthepeople/ui/components/ui/radio-group";
import { formText } from "@forthepeople/ui/lib/form-data";
import { cn } from "@forthepeople/ui/lib/utils";

import { mailboxColorOptions } from "@/lib/mailbox-colors";
import type { MailboxColor } from "@/lib/types/api";

const swatchClass: Record<MailboxColor, string> = {
  blue: "bg-chart-1 data-checked:bg-chart-1 dark:bg-chart-1 dark:data-checked:bg-chart-1",
  gray: "bg-chart-2 data-checked:bg-chart-2 dark:bg-chart-2 dark:data-checked:bg-chart-2",
  indigo: "bg-chart-3 data-checked:bg-chart-3 dark:bg-chart-3 dark:data-checked:bg-chart-3",
  teal: "bg-chart-4 data-checked:bg-chart-4 dark:bg-chart-4 dark:data-checked:bg-chart-4",
  pink: "bg-chart-5 data-checked:bg-chart-5 dark:bg-chart-5 dark:data-checked:bg-chart-5",
};

export function readMailboxColor(form: FormData, fallback: MailboxColor): MailboxColor {
  const value = formText(form, "color");

  return mailboxColorOptions.find((option) => option.value === value)?.value ?? fallback;
}

function MailboxColorPicker({ defaultValue }: { defaultValue: MailboxColor }) {
  return (
    <RadioGroup
      name="color"
      defaultValue={defaultValue}
      aria-label="Color"
      orientation="horizontal"
      className="flex w-full justify-between py-1"
    >
      {mailboxColorOptions.map(({ value, label }) => (
        <RadioGroupItem
          key={value}
          value={value}
          aria-label={label}
          className={cn(
            "size-9 border-0 ring-offset-2 ring-offset-card data-checked:border-0 data-checked:ring-2 data-checked:ring-foreground/50",
            swatchClass[value],
          )}
        />
      ))}
    </RadioGroup>
  );
}

export function MailboxColorField({ defaultValue }: { defaultValue: MailboxColor }) {
  return (
    <ListSection header="Color">
      <ListRow>
        <MailboxColorPicker defaultValue={defaultValue} />
      </ListRow>
    </ListSection>
  );
}
