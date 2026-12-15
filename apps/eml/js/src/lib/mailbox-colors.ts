import type { MailboxColor } from "@/lib/types/api";

interface MailboxColorOption {
  value: MailboxColor;
  label: string;
}

export const mailboxColorOptions: readonly MailboxColorOption[] = [
  { value: "blue", label: "Blue" },
  { value: "gray", label: "Gray" },
  { value: "indigo", label: "Indigo" },
  { value: "teal", label: "Teal" },
  { value: "pink", label: "Pink" },
];

export const mailboxColorClass: Record<MailboxColor, string> = {
  blue: "bg-chart-1",
  gray: "bg-chart-2",
  indigo: "bg-chart-3",
  teal: "bg-chart-4",
  pink: "bg-chart-5",
};
