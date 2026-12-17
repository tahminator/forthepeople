import { ForwardIcon, ReplyAllIcon, ReplyIcon } from "lucide-react";
import { Link } from "react-router";

import { Button } from "@forthepeople/ui/components/ui/button";

import { replyPath } from "@/lib/mail-folders";
import type { ReplyMode } from "@/lib/mail-folders";

const actions: { mode: ReplyMode; label: string; icon: typeof ReplyIcon }[] = [
  { mode: "reply", label: "Reply", icon: ReplyIcon },
  { mode: "reply_all", label: "Reply all", icon: ReplyAllIcon },
  { mode: "forward", label: "Forward", icon: ForwardIcon },
];

export function ReplyActions({ messageId }: { messageId: string }) {
  return (
    <div className="flex gap-2">
      {actions.map(({ mode, label, icon: Icon }) => (
        <Button key={mode} variant="outline" size="sm" className="h-9 flex-1 gap-1.5" asChild>
          <Link to={replyPath(mode, messageId)}>
            <Icon aria-hidden="true" />
            {label}
          </Link>
        </Button>
      ))}
    </div>
  );
}
