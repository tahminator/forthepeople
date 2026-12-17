import {
  CircleCheckIcon,
  InfoIcon,
  TriangleAlertIcon,
  OctagonXIcon,
  Loader2Icon,
} from "lucide-react";
import { Toaster as Sonner } from "sonner";
import type { ToasterProps } from "sonner";

const belowStatusBar = {
  top: "max(1rem, env(safe-area-inset-top))",
  left: "1rem",
  right: "1rem",
};

const Toaster = ({ theme = "system", ...props }: ToasterProps) => (
  <Sonner
    theme={theme}
    className="toaster group !inset-x-4 !z-50 !mx-auto !w-auto !max-w-sm !transform-none"
    offset={belowStatusBar}
    mobileOffset={belowStatusBar}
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
          "flex !w-full items-center gap-3 rounded-[24px] border border-border bg-popover/96 px-4 py-3 text-popover-foreground shadow-lg backdrop-blur-2xl",
        title: "text-[length:calc(14*var(--type-unit))] font-medium leading-snug text-foreground",
        description: "text-[length:calc(13*var(--type-unit))] leading-snug text-muted-foreground",
        content: "flex min-w-0 flex-1 flex-col gap-0.5",
        icon: "relative flex size-5 shrink-0 items-center justify-center",
        actionButton:
          "relative inline-flex h-8 shrink-0 items-center justify-center rounded-full bg-primary px-3 text-[length:calc(13*var(--type-unit))] font-medium text-primary-foreground transition-opacity after:absolute after:-inset-1.5 active:opacity-80",
        cancelButton:
          "relative inline-flex h-8 shrink-0 items-center justify-center rounded-full bg-muted px-3 text-[length:calc(13*var(--type-unit))] font-medium text-foreground transition-opacity after:absolute after:-inset-1.5 active:opacity-80",
        closeButton:
          "relative ml-auto inline-flex size-7 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors after:absolute after:-inset-2 hover:bg-muted/80 hover:text-foreground",
      },
    }}
    {...props}
  />
);

export { Toaster };
