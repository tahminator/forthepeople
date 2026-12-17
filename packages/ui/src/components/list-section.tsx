import { ChevronRightIcon } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { Link } from "react-router";
import type { LinkProps } from "react-router";

import { cn } from "@forthepeople/ui/lib/utils";

interface ListSectionProps {
  header?: ReactNode;
  footer?: ReactNode;
  label?: string | undefined;
  children: ReactNode;
}

export function ListSection({ header, footer, label, children }: ListSectionProps) {
  return (
    <section className="flex flex-col gap-1.5">
      {header === undefined ? null : (
        <h2 className="px-4 type-footnote text-muted-foreground uppercase">{header}</h2>
      )}
      <ul aria-label={label} className="overflow-hidden rounded-[26px] bg-card">
        {children}
      </ul>
      {footer === undefined ? null : (
        <div className="px-4 type-footnote text-muted-foreground">{footer}</div>
      )}
    </section>
  );
}

export function ListRow({ className, ...props }: ComponentProps<"li">) {
  return (
    <li
      className={cn(
        "relative flex min-h-13 items-center gap-3 px-4 py-2 not-first:before:absolute not-first:before:top-0 not-first:before:right-0 not-first:before:left-15 not-first:before:h-px not-first:before:scale-y-50 not-first:before:bg-border",
        className,
      )}
      {...props}
    />
  );
}

interface ListRowLabelProps {
  title: ReactNode;
  subtitle?: ReactNode;
}

export function ListRowLabel({ title, subtitle }: ListRowLabelProps) {
  return (
    <div className="min-w-0 flex-1">
      <div className="truncate type-body">{title}</div>
      {subtitle === undefined ? null : (
        <div className="truncate type-subheadline text-muted-foreground">{subtitle}</div>
      )}
    </div>
  );
}

const tones = {
  default: "",
  primary: "text-primary",
  destructive: "text-destructive",
};

interface ListRowBodyProps {
  leading?: ReactNode;
  title?: ReactNode;
  subtitle?: ReactNode;
  value?: string | undefined;
  trailing?: ReactNode;
  chevron?: boolean | undefined;
  tone?: keyof typeof tones | undefined;
  accessory?: ReactNode;
  children?: ReactNode;
}

const pressable =
  "flex min-h-13 min-w-0 flex-1 items-center gap-3 self-stretch pl-4 text-left outline-none focus-visible:bg-fill active:bg-fill disabled:pointer-events-none disabled:opacity-40 aria-disabled:pointer-events-none aria-disabled:text-muted-foreground";

function RowBody({
  leading,
  title,
  subtitle,
  value,
  trailing,
  chevron = false,
  children,
}: ListRowBodyProps) {
  return (
    <>
      {leading === undefined ? null : (
        <span className="flex shrink-0 items-center justify-center py-2">{leading}</span>
      )}
      <span className="relative flex min-w-0 flex-1 items-center gap-3 self-stretch py-2 pr-4 group-not-first/row:before:absolute group-not-first/row:before:top-0 group-not-first/row:before:-right-[100vw] group-not-first/row:before:left-0 group-not-first/row:before:h-px group-not-first/row:before:scale-y-50 group-not-first/row:before:bg-border">
        {children ?? <ListRowLabel title={title} subtitle={subtitle} />}
        {value === undefined || value === "" ? null : (
          <span className="max-w-36 shrink-0 truncate type-subheadline text-muted-foreground">
            {value}
          </span>
        )}
        {trailing}
        {chevron ? (
          <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        ) : null}
      </span>
    </>
  );
}

function RowItem({ accessory, children }: { accessory: ReactNode; children: ReactNode }) {
  return (
    <li className={cn("group/row flex items-center", accessory === undefined ? null : "pr-1")}>
      {children}
      {accessory}
    </li>
  );
}

type ListLinkRowProps = ListRowBodyProps &
  Omit<LinkProps, "children" | "className" | "title"> & { disabled?: boolean };

export function ListLinkRow({
  leading,
  title,
  subtitle,
  value,
  trailing,
  chevron,
  tone = "default",
  accessory,
  children,
  disabled = false,
  ...link
}: ListLinkRowProps) {
  const body = (
    <RowBody
      leading={leading}
      title={title}
      subtitle={subtitle}
      value={value}
      trailing={trailing}
      chevron={chevron}
    >
      {children}
    </RowBody>
  );

  return (
    <RowItem accessory={accessory}>
      {disabled ? (
        <span aria-disabled="true" className={pressable}>
          {body}
        </span>
      ) : (
        <Link {...link} className={cn(pressable, tones[tone])}>
          {body}
        </Link>
      )}
    </RowItem>
  );
}

type ListButtonRowProps = ListRowBodyProps & Omit<ComponentProps<"button">, "children" | "title">;

export function ListButtonRow({
  leading,
  title,
  subtitle,
  value,
  trailing,
  chevron,
  tone = "default",
  accessory,
  children,
  className,
  ...button
}: ListButtonRowProps) {
  return (
    <RowItem accessory={accessory}>
      <button type="button" {...button} className={cn(pressable, tones[tone], className)}>
        <RowBody
          leading={leading}
          title={title}
          subtitle={subtitle}
          value={value}
          trailing={trailing}
          chevron={chevron}
        >
          {children}
        </RowBody>
      </button>
    </RowItem>
  );
}

type ListLabelRowProps = ListRowBodyProps & Omit<ComponentProps<"label">, "children" | "title">;

export function ListLabelRow({
  leading,
  title,
  subtitle,
  value,
  trailing,
  chevron,
  accessory,
  children,
  ...label
}: ListLabelRowProps) {
  return (
    <RowItem accessory={accessory}>
      <label {...label} className={pressable}>
        <RowBody
          leading={leading}
          title={title}
          subtitle={subtitle}
          value={value}
          trailing={trailing}
          chevron={chevron}
        >
          {children}
        </RowBody>
      </label>
    </RowItem>
  );
}
