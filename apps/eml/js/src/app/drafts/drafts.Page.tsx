import { useSearchParams } from "react-router";
import { z } from "zod";

import { Page } from "@forthepeople/ui/components/page";

import { DraftList } from "@/app/drafts/_components/draft-list";

const scopeSchema = z.uuid();

export function DraftsPage() {
  const [params] = useSearchParams();
  const requested = scopeSchema.safeParse(params.get("mailbox"));
  const scope = requested.success ? requested.data : "all";

  return (
    <Page title="Drafts">
      <DraftList key={scope} scope={scope} />
    </Page>
  );
}
