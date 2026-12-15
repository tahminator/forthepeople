import { useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { replyPath, threadPath, undoTarget } from "@/lib/mail-folders";
import type { ReplyMode } from "@/lib/mail-folders";
import { useMoveThread, useUpdateThread } from "@/lib/queries/threads";
import { formatAddresses } from "@/lib/recipients";
import type { Address, ThreadFolder, ThreadSummary } from "@/lib/types/api";

export interface EmailContextTarget {
  threadId: string;
  messageId: string;
  subject: string;
  snippet: string;
  from: Address;
  isStarred: boolean;
  isUnread: boolean;
  folder?: ThreadFolder | undefined;
  summary?: ThreadSummary | undefined;
  backLabel?: string | undefined;
  showOpen?: boolean | undefined;
  showReplyAll?: boolean | undefined;
  onArchive?: (() => void) | undefined;
  onTrash?: (() => void) | undefined;
  onToggleStar?: (() => void) | undefined;
  onToggleRead?: (() => void) | undefined;
  onPaste?: ((text: string) => void) | undefined;
}

function formatSubject(subject: string): string {
  return subject === "" ? "(no subject)" : subject;
}

function formatEmailSummary(target: EmailContextTarget): string {
  const title = formatSubject(target.subject);
  const sender = formatAddresses([target.from]);
  const snippet = target.snippet.trim();

  return snippet === "" ? `${title} — ${sender}` : `${title} — ${sender}\n${snippet}`;
}

async function copyToClipboard(text: string, successLabel: string) {
  try {
    await navigator.clipboard.writeText(text);
    toast(successLabel);
  } catch {
    toast.error("Couldn’t copy to clipboard");
  }
}

async function readClipboardText(): Promise<string | null> {
  try {
    const text = await navigator.clipboard.readText();

    return text.trim();
  } catch {
    toast.error("Couldn’t read clipboard");

    return null;
  }
}

async function shareEmail(target: EmailContextTarget) {
  const title = formatSubject(target.subject);
  const summary = formatEmailSummary(target);
  const url = new URL(threadPath(target.threadId), globalThis.location.origin).toString();
  const shareFn: unknown = Reflect.get(navigator, "share");

  if (typeof shareFn === "function") {
    try {
      await navigator.share({ title, text: summary, url });

      return;
    } catch (error) {
      if (error instanceof Error && error.name === "AbortError") {
        return;
      }
    }
  }

  await copyToClipboard(`${summary}\n${url}`, "Copied shareable link & summary");
}

function useMoveToInbox(target: EmailContextTarget) {
  const move = useMoveThread();
  const restoreTo = target.folder === undefined ? null : undoTarget(target.folder);

  return () => {
    const summaryPart = target.summary === undefined ? {} : { summary: target.summary };

    move.mutate(
      { threadId: target.threadId, to: "inbox", ...summaryPart },
      {
        onSuccess: () => {
          toast("Moved to Inbox", {
            action:
              restoreTo === null
                ? undefined
                : {
                    label: "Undo",
                    onClick: () => {
                      move.mutate({ threadId: target.threadId, to: restoreTo, ...summaryPart });
                    },
                  },
          });
        },
        onError: () => {
          toast.error("Couldn’t move that conversation");
        },
      },
    );
  };
}

export function useEmailContextActions(target: EmailContextTarget) {
  const navigate = useNavigate();
  const update = useUpdateThread();
  const [selectedText, setSelectedText] = useState("");
  const moveToInbox = useMoveToInbox(target);

  const onOpenChange = (open: boolean) => {
    if (open) {
      setSelectedText(globalThis.getSelection()?.toString().trim() ?? "");
    }
  };

  const paste = async () => {
    const text = await readClipboardText();

    if (text === null) {
      return;
    }

    if (text === "") {
      toast("Clipboard is empty");

      return;
    }

    if (target.onPaste !== undefined) {
      target.onPaste(text);
      toast("Pasted into search");

      return;
    }

    void navigate(replyPath("reply", target.messageId));
    toast("Ready to paste in reply");
  };

  return {
    hasSelection: selectedText !== "",
    canMoveToInbox:
      target.folder === "archive" || target.folder === "trash" || target.folder === "spam",
    onOpenChange,
    open: () => {
      const state = target.backLabel === undefined ? undefined : { backLabel: target.backLabel };

      void navigate(threadPath(target.threadId), { state });
    },
    reply: (mode: ReplyMode) => {
      void navigate(replyPath(mode, target.messageId));
    },
    toggleStar: () => {
      if (target.onToggleStar === undefined) {
        update.mutate({
          params: { path: { threadId: target.threadId } },
          body: { starred: !target.isStarred },
        });
      } else {
        target.onToggleStar();
      }
    },
    toggleRead: () => {
      if (target.onToggleRead === undefined) {
        update.mutate({
          params: { path: { threadId: target.threadId } },
          body: { read: target.isUnread },
        });
      } else {
        target.onToggleRead();
      }
    },
    moveToInbox,
    archive: target.onArchive,
    trash: target.onTrash,
    copy: () =>
      selectedText === ""
        ? copyToClipboard(formatEmailSummary(target), "Copied email summary")
        : copyToClipboard(selectedText, "Copied selected text"),
    copySender: () => copyToClipboard(target.from.email, "Copied sender email"),
    paste,
    share: () => shareEmail(target),
  };
}
