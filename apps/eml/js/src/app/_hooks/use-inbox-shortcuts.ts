import { useLocation, useNavigate } from "react-router";

import type { ThreadSelection } from "@/app/_hooks/use-thread-selection";
import { useKeyboardShortcuts } from "@/lib/hooks/use-keyboard-shortcuts";
import { composePath } from "@/lib/mail-folders";
import type { ThreadSummary } from "@/lib/types/api";

interface InboxShortcutOptions {
  threads: readonly ThreadSummary[];
  mailboxId: string | null;
  selection: ThreadSelection;
  onArchive: ((thread: ThreadSummary) => void) | undefined;
  onTrash: ((thread: ThreadSummary) => void) | undefined;
  bulk: { archive: (() => void) | undefined; trash: (() => void) | undefined };
}

function rowLinks(): HTMLElement[] {
  return [...document.querySelectorAll<HTMLElement>("[data-thread-id]")];
}

function focusedThreadId(): string | null {
  const active = document.activeElement;

  if (!(active instanceof HTMLElement)) {
    return null;
  }

  const row = active.closest<HTMLElement>("[data-thread-id]");

  return row?.dataset["threadId"] ?? null;
}

function moveFocus(step: number) {
  const links = rowLinks();
  const active = document.activeElement;
  const current = active instanceof HTMLElement ? links.indexOf(active) : -1;
  const next = links[current === -1 ? 0 : Math.min(links.length - 1, Math.max(0, current + step))];

  next?.focus();
  next?.scrollIntoView({ block: "nearest" });
}

function focusSearch() {
  document.querySelector<HTMLInputElement>("input[type='search']")?.focus();
}

export function useInboxShortcuts({
  threads,
  mailboxId,
  selection,
  onArchive,
  onTrash,
  bulk,
}: InboxShortcutOptions) {
  const location = useLocation();
  const navigate = useNavigate();

  const focused = (): ThreadSummary | undefined => {
    const id = focusedThreadId();

    return threads.find((thread) => thread.id === id);
  };

  const onFocused = (run: ((thread: ThreadSummary) => void) | undefined) => () => {
    const thread = focused();

    if (thread === undefined || run === undefined) {
      return;
    }

    moveFocus(1);
    run(thread);
  };

  useKeyboardShortcuts(
    location.pathname === "/",
    new Map([
      [
        "j",
        () => {
          moveFocus(1);
        },
      ],
      [
        "k",
        () => {
          moveFocus(-1);
        },
      ],
      [
        "x",
        () => {
          const thread = focused();

          if (thread !== undefined) {
            selection.toggle(thread.id);
          }
        },
      ],
      ["e", selection.selecting ? (bulk.archive ?? (() => {})) : onFocused(onArchive)],
      ["#", selection.selecting ? (bulk.trash ?? (() => {})) : onFocused(onTrash)],
      ["Escape", selection.clear],
      [
        "c",
        () => {
          void navigate(composePath(mailboxId));
        },
      ],
      ["/", focusSearch],
    ]),
  );
}
