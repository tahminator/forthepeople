import { ShieldAlertIcon, ShieldCheckIcon } from "lucide-react";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { RevokeGrantButton } from "@/app/apps/_components/revoke-grant-button";
import { accessSummary, appForResource, consentFor } from "@/lib/app-consent";
import type { AppAccess, OAuthGrant } from "@/lib/types/api";

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" });

function grantSubtitle(app: string, grant: OAuthGrant): string {
  const consent = consentFor(app);
  const access =
    consent === undefined ? "No longer available" : accessSummary(consent, grant.scopes);
  const used =
    grant.lastUsedAt === null
      ? "never used"
      : `used ${dateFormat.format(new Date(grant.lastUsedAt))}`;

  return `${app} · ${access} · connected ${dateFormat.format(new Date(grant.createdAt))} · ${used}`;
}

interface GrantListProps {
  apps: AppAccess[];
  grants: OAuthGrant[];
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
}

export function GrantList({ apps, grants, hasMore, loadingMore, onLoadMore }: GrantListProps) {
  return (
    <PagedListSection
      header="Apps with access"
      label="Connected apps"
      hasMore={hasMore}
      loadingMore={loadingMore}
      onLoadMore={onLoadMore}
    >
      {grants.map((grant) => {
        const app = appForResource(apps, grant.resource)?.app ?? new URL(grant.resource).host;

        return (
          <ListRow key={grant.id}>
            {grant.verified ? (
              <ShieldCheckIcon
                className="size-5 shrink-0 text-muted-foreground"
                aria-label="Verified"
              />
            ) : (
              <ShieldAlertIcon
                className="size-5 shrink-0 text-destructive"
                aria-label="Unverified"
              />
            )}
            <ListRowLabel
              title={
                grant.clientHost === ""
                  ? grant.clientName
                  : `${grant.clientName} · ${grant.clientHost}`
              }
              subtitle={grantSubtitle(app, grant)}
            />
            <RevokeGrantButton grant={grant} app={app} />
          </ListRow>
        );
      })}
    </PagedListSection>
  );
}

export function GrantListSkeleton() {
  return (
    <ListSection header="Apps with access">
      <ListRow>
        <Skeleton className="h-10 w-full" />
      </ListRow>
    </ListSection>
  );
}
