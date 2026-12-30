import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

import { SpotifyPersonRow } from "@/components/spotify-person-row";
import { useSpotifyPeople } from "@/lib/queries/spotify-people";

const dashboardUrl = "https://developer.spotify.com/dashboard";

function summary(used: number, limit: number): string {
  if (used >= limit) {
    return "Nobody else can join";
  }

  return limit - used === 1 ? "1 spot left" : `${String(limit - used)} spots left`;
}

function UsageRow({ used, limit }: { used: number; limit: number }) {
  const low = limit - used <= 1;

  return (
    <ListRow>
      <div className="flex min-w-0 flex-1 flex-col gap-2 py-1">
        <div className="flex items-baseline justify-between gap-3">
          <span className="type-body tabular-nums">
            {used} of {limit} taken
          </span>
          <span
            className={cn(
              "text-right type-subheadline",
              low ? "text-destructive" : "text-muted-foreground",
            )}
          >
            {summary(used, limit)}
          </span>
        </div>
        <div aria-hidden="true" className="flex gap-1">
          {Array.from({ length: limit }, (_item, spot) => (
            <span
              key={spot}
              className={cn(
                "h-1.5 flex-1 rounded-full bg-fill",
                spot < used && (low ? "bg-destructive" : "bg-primary"),
              )}
            />
          ))}
        </div>
      </div>
    </ListRow>
  );
}

const footer = (
  <>
    Counts everyone who has signed in with spot’s Client ID, once each. spot can’t read the list in{" "}
    <a href={dashboardUrl} target="_blank" rel="noreferrer" className="text-primary underline">
      Spotify’s dashboard
    </a>
    , so someone you added there shows up after they first sign in.
  </>
);

export function SpotifyPeople() {
  const people = useSpotifyPeople();

  return (
    <QueryContent
      query={people}
      skeleton={<Skeleton className="h-40 w-full rounded-[26px]" />}
      errorTitle="Couldn’t load who uses Spotify"
    >
      {({ people: list, limit }) => (
        <ListSection header="Spotify spots" footer={footer}>
          <UsageRow used={list.length} limit={limit} />
          {list.map((person) => (
            <SpotifyPersonRow key={person.id} person={person} />
          ))}
        </ListSection>
      )}
    </QueryContent>
  );
}
