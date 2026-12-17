import { ChevronDownIcon } from "lucide-react";
import { useState } from "react";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
  DialogTrigger,
} from "@forthepeople/ui/components/ui/dialog";

import { FoldersSection } from "@/app/_components/inbox/folders-section";
import { MailboxesSection, ManageSection } from "@/app/_components/inbox/switcher-sections";
import { MailboxDot } from "@/components/mailbox-dot";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { scopeName } from "@/lib/mail-folders";
import type { UnreadCounts } from "@/lib/types/api";

interface MailboxSwitcherProps {
  scope: MailboxScope;
  counts: UnreadCounts | undefined;
  subtitle: string;
}

export function MailboxSwitcher({ scope, counts, subtitle }: MailboxSwitcherProps) {
  const [open, setOpen] = useState(false);
  const close = () => {
    setOpen(false);
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <button
          type="button"
          className="flex min-w-0 flex-col items-start text-left outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
          aria-label={`${scopeName(scope.mailbox)}, ${subtitle}. Change mailbox or folder`}
        >
          <span className="flex max-w-full items-center gap-2">
            {scope.mailbox === null ? null : <MailboxDot color={scope.mailbox.color} />}
            <span className="truncate type-large-title font-bold">{scopeName(scope.mailbox)}</span>
            <ChevronDownIcon
              className="mt-1 size-5 shrink-0 text-muted-foreground"
              aria-hidden="true"
            />
          </span>
          <span className="type-subheadline text-muted-foreground">{subtitle}</span>
        </button>
      </DialogTrigger>
      <DialogContent
        showCloseButton={false}
        className="top-auto bottom-[max(env(safe-area-inset-bottom),0.5rem)] max-h-[85dvh] translate-y-0 grid-cols-[minmax(0,1fr)] gap-5 overflow-x-hidden p-4 data-open:zoom-in-100 data-open:slide-in-from-bottom-8 data-closed:zoom-out-100 data-closed:slide-out-to-bottom-8"
      >
        <DialogTitle className="sr-only">Mailboxes and folders</DialogTitle>
        <DialogDescription className="sr-only">
          Choose which mailbox and folder to show.
        </DialogDescription>
        <MailboxesSection scope={scope} counts={counts} onDone={close} />
        <FoldersSection scope={scope} counts={counts} onDone={close} />
        <ManageSection scope={scope} onDone={close} />
      </DialogContent>
    </Dialog>
  );
}
