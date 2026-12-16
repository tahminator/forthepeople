import { useSearchParams } from "react-router";
import { z } from "zod";

import { DraftList } from "@/app/drafts/_components/draft-list";
import { PageHeader } from "@/components/page-header";

const scopeSchema = z.uuid();

export function DraftsPage() {
  const [params] = useSearchParams();
  const requested = scopeSchema.safeParse(params.get("mailbox"));
  const scope = requested.success ? requested.data : "all";

  return (
    <>
      <PageHeader title="Drafts" />
      <DraftList key={scope} scope={scope} />
    </>
  );
}
