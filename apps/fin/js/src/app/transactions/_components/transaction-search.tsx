import { CalendarRangeIcon, DollarSignIcon } from "lucide-react";
import { useState } from "react";
import type { ReactNode } from "react";
import { useSearchParams } from "react-router";

import { SearchField } from "@forthepeople/ui/components/search-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Input } from "@forthepeople/ui/components/ui/input";
import { Label } from "@forthepeople/ui/components/ui/label";
import { Popover, PopoverContent, PopoverTrigger } from "@forthepeople/ui/components/ui/popover";
import { formatShortDate } from "@forthepeople/ui/lib/format";

import { cleanAmount } from "@/lib/transaction-search";
import type { TransactionSearch, TransactionSearchKey } from "@/lib/transaction-search";

const amountPattern = String.raw`\$?[0-9,]+(\.[0-9]{1,2})?`;

type Updates = Partial<Record<TransactionSearchKey, string>>;

interface RangeField {
  key: TransactionSearchKey;
  label: string;
  placeholder?: string;
}

interface RangeChipProps {
  label: string;
  icon: ReactNode;
  summary: string | null;
  type: "date" | "text";
  fields: readonly [RangeField, RangeField];
  search: TransactionSearch;
  onApply: (updates: Updates) => void;
}

function readFields(
  form: HTMLFormElement,
  fields: readonly RangeField[],
  amount: boolean,
): Updates {
  const data = new FormData(form);

  return Object.fromEntries(
    fields.map(({ key }) => {
      const raw = data.get(key);
      const value = typeof raw === "string" ? raw.trim() : "";

      return [key, amount ? cleanAmount(value) : value];
    }),
  );
}

function RangeChip({ label, icon, summary, type, fields, search, onApply }: RangeChipProps) {
  const [open, setOpen] = useState(false);
  const amount = type === "text";
  const apply = (updates: Updates) => {
    onApply(updates);
    setOpen(false);
  };

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          size="sm"
          variant={summary === null ? "outline" : "default"}
          aria-pressed={summary !== null}
          className="h-9 w-full min-w-0 justify-center gap-1.5 rounded-full px-3"
        >
          {icon}
          <span className="truncate">{summary ?? label}</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent align="start" className="w-72 max-w-[calc(100vw-2rem)] p-3">
        <form
          className="flex flex-col gap-3"
          onSubmit={(event) => {
            event.preventDefault();
            apply(readFields(event.currentTarget, fields, amount));
          }}
        >
          <div className="grid grid-cols-2 gap-3">
            {fields.map((field) => (
              <div key={field.key} className="flex min-w-0 flex-col gap-1">
                <Label
                  htmlFor={`search-${field.key}`}
                  className="type-footnote text-muted-foreground"
                >
                  {field.label}
                </Label>
                <Input
                  id={`search-${field.key}`}
                  name={field.key}
                  type={type}
                  defaultValue={search[field.key]}
                  placeholder={field.placeholder}
                  inputMode={amount ? "decimal" : undefined}
                  pattern={amount ? amountPattern : undefined}
                />
              </div>
            ))}
          </div>
          <div className="flex gap-2">
            <Button
              type="button"
              variant="outline"
              className="flex-1"
              onClick={() => {
                apply(Object.fromEntries(fields.map(({ key }) => [key, ""])));
              }}
            >
              Clear
            </Button>
            <Button type="submit" className="flex-1">
              Apply
            </Button>
          </div>
        </form>
      </PopoverContent>
    </Popover>
  );
}

function rangeSummary(
  from: string | undefined,
  to: string | undefined,
  format: (value: string) => string,
) {
  if (from === undefined && to === undefined) {
    return null;
  }

  if (to === undefined) {
    return `From ${format(from ?? "")}`;
  }

  return from === undefined ? `Until ${format(to)}` : `${format(from)} – ${format(to)}`;
}

function dollars(value: string): string {
  return `$${value}`;
}

export function TransactionSearchBar({ search }: { search: TransactionSearch }) {
  const [searchParams, setSearchParams] = useSearchParams();
  const update = (updates: Updates) => {
    const params = new URLSearchParams(searchParams);

    for (const [key, value] of Object.entries(updates)) {
      if (value === "") {
        params.delete(key);
      } else {
        params.set(key, value);
      }
    }

    setSearchParams(params, { replace: true });
  };

  return (
    <div className="flex flex-col gap-3">
      <SearchField
        committed={search.search ?? ""}
        onCommit={(value) => {
          update({ search: value.trim() });
        }}
        label="Search by name, merchant or amount"
        placeholder="Name, merchant or $ amount"
      />
      <fieldset aria-label="Filters" className="grid w-full grid-cols-2 gap-2 border-0 p-0">
        <RangeChip
          label="Dates"
          icon={<CalendarRangeIcon aria-hidden="true" />}
          summary={rangeSummary(search.from, search.to, formatShortDate)}
          type="date"
          fields={[
            { key: "from", label: "From" },
            { key: "to", label: "To" },
          ]}
          search={search}
          onApply={update}
        />
        <RangeChip
          label="Amount"
          icon={<DollarSignIcon aria-hidden="true" />}
          summary={rangeSummary(search.minAmount, search.maxAmount, dollars)}
          type="text"
          fields={[
            { key: "minAmount", label: "Min $", placeholder: "0" },
            { key: "maxAmount", label: "Max $", placeholder: "Any" },
          ]}
          search={search}
          onApply={update}
        />
      </fieldset>
    </div>
  );
}
