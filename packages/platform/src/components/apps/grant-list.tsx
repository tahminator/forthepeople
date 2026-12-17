import { ShieldAlertIcon, ShieldCheckIcon } from "lucide-react";

import { RevokeGrantButton } from "@forthepeople/platform/components/apps/revoke-grant-button";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import type { ConsentConfig } from "@forthepeople/platform/lib/app-config";
import type { OAuthGrant, OAuthScope } from "@forthepeople/platform/lib/types/api";
import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" });

function accessSummary(consent: ConsentConfig, scopes: OAuthScope[]): string {
  const exclusive = consent.exclusiveScope;

  if (exclusive !== undefined && scopes.includes(exclusive.scope)) {
    return exclusive.summary;
  }

  const extras = consent.optionalScopes
    .filter((option) => scopes.includes(option.scope))
    .map((option) => option.short);

  return extras.length === 0 ? "Read only" : ["Read", ...extras].join(" + ");
}

function grantSubtitle(consent: ConsentConfig, grant: OAuthGrant): string {
  const access = accessSummary(consent, grant.scopes);
  const used =
    grant.lastUsedAt === null
      ? "never used"
      : `used ${dateFormat.format(new Date(grant.lastUsedAt))}`;

  return `${access} · connected ${dateFormat.format(new Date(grant.createdAt))} · ${used}`;
}

interface GrantListProps {
  grants: OAuthGrant[];
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
}

export function GrantList({ grants, hasMore, loadingMore, onLoadMore }: GrantListProps) {
  const { consent } = useAppConfig();

  return (
    <PagedListSection
      header="Apps with access"
      label="Connected apps"
      hasMore={hasMore}
      loadingMore={loadingMore}
      onLoadMore={onLoadMore}
    >
      {grants.map((grant) => (
        <ListRow key={grant.id}>
          {grant.verified ? (
            <ShieldCheckIcon
              className="size-5 shrink-0 text-muted-foreground"
              aria-label="Verified"
            />
          ) : (
            <ShieldAlertIcon className="size-5 shrink-0 text-destructive" aria-label="Unverified" />
          )}
          <ListRowLabel
            title={
              grant.clientHost === ""
                ? grant.clientName
                : `${grant.clientName} · ${grant.clientHost}`
            }
            subtitle={grantSubtitle(consent, grant)}
          />
          <RevokeGrantButton grant={grant} />
        </ListRow>
      ))}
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
