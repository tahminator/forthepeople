import type { AccountColor } from "@/lib/types/calendar";

interface AccountColorOption {
  value: AccountColor;
  label: string;
}

export const accountColorOptions: readonly AccountColorOption[] = [
  { value: "blue", label: "Blue" },
  { value: "gray", label: "Gray" },
  { value: "indigo", label: "Indigo" },
  { value: "teal", label: "Teal" },
  { value: "pink", label: "Pink" },
];

export const accountColorValue: Record<AccountColor, string> = {
  blue: "var(--chart-1)",
  gray: "var(--chart-2)",
  indigo: "var(--chart-3)",
  teal: "var(--chart-4)",
  pink: "var(--chart-5)",
};

export const accountColorClass: Record<AccountColor, string> = {
  blue: "bg-chart-1",
  gray: "bg-chart-2",
  indigo: "bg-chart-3",
  teal: "bg-chart-4",
  pink: "bg-chart-5",
};
