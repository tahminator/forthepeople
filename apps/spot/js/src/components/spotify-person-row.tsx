import type { components } from "@app/api-schema";
import { MusicIcon, Trash2Icon } from "lucide-react";
import { toast } from "sonner";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { ListRow, ListRowLabel } from "@forthepeople/ui/components/list-section";
import { Badge } from "@forthepeople/ui/components/ui/badge";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useRemoveSpotifyPerson } from "@/lib/queries/spotify-people";

type Person = components["schemas"]["SpotifyPerson"];

function RemovePerson({ person }: { person: Person }) {
  const remove = useRemoveSpotifyPerson();

  return (
    <ConfirmActionButton
      label={`Stop counting ${person.displayName}`}
      icon={<Trash2Icon />}
      size="icon"
      pending={remove.isPending}
      title={`Stop counting ${person.displayName}?`}
      description="Remove them in Spotify’s developer dashboard first. If they can still use spot, they’ll be counted again."
      confirmLabel="Stop counting"
      onConfirm={() => {
        remove.mutate(
          { params: { path: { spotifyUserId: person.id } } },
          {
            onError: (error) => {
              toast.error(errorMessage(error));
            },
          },
        );
      }}
    />
  );
}

export function SpotifyPersonRow({ person }: { person: Person }) {
  return (
    <ListRow>
      <span className="flex size-8 shrink-0 items-center justify-center self-start rounded-full bg-chart-5/15 text-chart-5">
        <MusicIcon className="size-4" aria-hidden="true" />
      </span>
      <div className="min-w-0 flex-1">
        <ListRowLabel
          title={person.displayName}
          subtitle={person.email ?? "No longer allowed in spot"}
        />
        <div className="flex flex-wrap gap-1 pt-1">
          {person.webSeenAt === undefined ? null : <Badge variant="secondary">Phone and web</Badge>}
          {person.macSeenAt === undefined ? null : <Badge variant="secondary">Desktop app</Badge>}
        </div>
      </div>
      <RemovePerson person={person} />
    </ListRow>
  );
}
