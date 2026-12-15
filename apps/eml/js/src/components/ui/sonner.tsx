import {
  CircleCheckIcon,
  InfoIcon,
  TriangleAlertIcon,
  OctagonXIcon,
  Loader2Icon,
} from "lucide-react";
import { Toaster as Sonner } from "sonner";
import type { ToasterProps } from "sonner";

const Toaster = ({ theme = "system", ...props }: ToasterProps) => (
  <Sonner
    theme={theme}
    className="toaster group"
    icons={{
      success: <CircleCheckIcon className="size-4.5 text-success" />,
      info: <InfoIcon className="size-4.5 text-primary" />,
      warning: <TriangleAlertIcon className="size-4.5 text-warning" />,
      error: <OctagonXIcon className="size-4.5 text-destructive" />,
      loading: <Loader2Icon className="size-4.5 animate-spin text-muted-foreground" />,
    }}
    toastOptions={{
      unstyled: true,
      classNames: {
        toast:
          "flex w-full items-center gap-3 rounded-[24px] border border-border bg-popover/92 px-4 py-3 text-popover-foreground shadow-lg backdrop-blur-xl",
        title: "text-[length:calc(14*var(--type-unit))] font-medium leading-snug text-foreground",
        description: "text-[length:calc(13*var(--type-unit))] leading-snug text-muted-foreground",
        content: "flex min-w-0 flex-1 flex-col gap-0.5",
        icon: "flex size-5 shrink-0 items-center justify-center",
        actionButton:
          "inline-flex h-8 shrink-0 items-center justify-center rounded-full bg-primary px-3 text-[length:calc(13*var(--type-unit))] font-medium text-primary-foreground transition-opacity active:opacity-80",
        cancelButton:
          "inline-flex h-8 shrink-0 items-center justify-center rounded-full bg-muted px-3 text-[length:calc(13*var(--type-unit))] font-medium text-foreground transition-opacity active:opacity-80",
        closeButton:
          "ml-auto inline-flex size-7 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-muted/80 hover:text-foreground",
      },
    }}
    {...props}
  />
);

export { Toaster };
