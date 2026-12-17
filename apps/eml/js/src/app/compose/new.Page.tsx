import { useLocation, useNavigate, useSearchParams } from "react-router";
import { z } from "zod";

import { useOnceWhen } from "@forthepeople/ui/lib/hooks/use-once-when";

import { ComposerError, ComposerLoading } from "@/app/compose/_components/composer-state";
import { useCreateDraft } from "@/lib/queries/drafts";
import type { CreateDraftBody } from "@/lib/types/api";

const modeSchema = z.enum(["new", "reply", "reply_all", "forward"]);

const idSchema = z.uuid();

function readBody(params: URLSearchParams): CreateDraftBody {
  const mailboxId = idSchema.safeParse(params.get("mailbox"));
  const messageId = idSchema.safeParse(params.get("messageId"));
  const mode = modeSchema.safeParse(params.get("mode"));

  return {
    mode: mode.success ? mode.data : "new",
    ...(mailboxId.success ? { mailboxId: mailboxId.data } : {}),
    ...(messageId.success ? { messageId: messageId.data } : {}),
  };
}

export function NewDraftPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const location = useLocation();
  const create = useCreateDraft();
  const atRoot = location.key === "default";

  const start = () => {
    create.mutate(
      { body: readBody(params) },
      {
        onSuccess: (draft) => {
          void navigate(`/compose/${draft.id}`, {
            replace: true,
            ...(atRoot ? { state: { root: true } } : {}),
          });
        },
      },
    );
  };

  const retry = () => {
    start();

    return Promise.resolve();
  };

  useOnceWhen(true, start);

  if (create.isError) {
    return <ComposerError title="Couldn’t start a message" error={create.error} onRetry={retry} />;
  }

  return <ComposerLoading />;
}
