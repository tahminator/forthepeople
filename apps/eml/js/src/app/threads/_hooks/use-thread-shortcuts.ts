import { useLocation, useNavigate } from "react-router";

import { useKeyboardShortcuts } from "@/lib/hooks/use-keyboard-shortcuts";
import { replyPath } from "@/lib/mail-folders";

interface ThreadShortcutOptions {
  messageId: string | undefined;
  onArchive: (() => void) | undefined;
  onTrash: (() => void) | undefined;
  onStar: () => void;
  onMarkUnread: () => void;
  onBack: () => void;
}

const noop = () => {};

export function useThreadShortcuts({
  messageId,
  onArchive,
  onTrash,
  onStar,
  onMarkUnread,
  onBack,
}: ThreadShortcutOptions) {
  const navigate = useNavigate();
  const location = useLocation();

  const reply = (mode: "reply" | "reply_all" | "forward") => () => {
    if (messageId !== undefined) {
      void navigate(replyPath(mode, messageId));
    }
  };

  useKeyboardShortcuts(
    location.pathname.startsWith("/threads/"),
    new Map([
      ["r", reply("reply")],
      ["a", reply("reply_all")],
      ["f", reply("forward")],
      ["e", onArchive ?? noop],
      ["#", onTrash ?? noop],
      ["s", onStar],
      ["u", onMarkUnread],
      ["Escape", onBack],
    ]),
  );
}
