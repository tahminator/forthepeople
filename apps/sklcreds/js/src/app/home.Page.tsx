import { Page } from "@forthepeople/ui/components/page";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";

import { NoCredentials } from "@/app/_components/credentials/no-credentials";
import { SavedCredentials } from "@/app/_components/credentials/saved-credentials";
import { useCredentials } from "@/lib/queries/credentials";

export function HomePage() {
  const credentials = useCredentials();

  return (
    <Page title="School login">
      <QueryContent
        query={credentials}
        skeleton={<DetailListSkeleton sections={[5, 1]} />}
        errorTitle="Couldn’t load your school login"
      >
        {(status) =>
          status.credentials === undefined ? (
            <NoCredentials />
          ) : (
            <SavedCredentials credentials={status.credentials} />
          )
        }
      </QueryContent>
    </Page>
  );
}
