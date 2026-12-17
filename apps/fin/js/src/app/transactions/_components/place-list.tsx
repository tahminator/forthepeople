import { ListButtonRow, ListSection } from "@forthepeople/ui/components/list-section";

import { placeSummary } from "@/lib/places";
import type { Place } from "@/lib/places";

export function PlaceList({
  places,
  onSelect,
}: {
  places: readonly Place[];
  onSelect: (key: string) => void;
}) {
  const sorted = places.toSorted(
    (left, right) =>
      right.transactions.length - left.transactions.length || left.name.localeCompare(right.name),
  );

  return (
    <ListSection header={`${places.length} places`} label="Places">
      {sorted.map((place) => (
        <ListButtonRow
          key={place.key}
          title={place.name}
          subtitle={placeSummary(place)}
          chevron
          onClick={() => {
            onSelect(place.key);
          }}
        />
      ))}
    </ListSection>
  );
}
