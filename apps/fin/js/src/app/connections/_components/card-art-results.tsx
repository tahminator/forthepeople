import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

import { useCardArtSearch } from "@/lib/queries/card-art";
import type { CatalogCard } from "@/lib/types/api";

interface CardArtResultsProps {
  query: string;
  selectedCardId: string | null;
  onChoose: (cardId: string) => void;
}

export function CardArtResults({ query, selectedCardId, onChoose }: CardArtResultsProps) {
  const search = useCardArtSearch(query);

  if (query === "") {
    return (
      <p className="px-1 type-subheadline text-muted-foreground">Search for your card by name.</p>
    );
  }

  return (
    <QueryContent
      query={search}
      skeleton={<CardArtSkeleton />}
      isEmpty={(cards) => cards.length === 0}
      empty={
        <p className="px-1 type-subheadline text-muted-foreground">
          No cards with artwork match “{query}”.
        </p>
      }
    >
      {(cards) => <CardArtGrid cards={cards} selectedCardId={selectedCardId} onChoose={onChoose} />}
    </QueryContent>
  );
}

function CardArtSkeleton() {
  return (
    <div className="grid grid-cols-2 gap-2" aria-label="Loading card results">
      {["one", "two", "three", "four"].map((key) => (
        <div key={key} className="flex flex-col gap-1.5 rounded-2xl bg-card p-2">
          <Skeleton className="aspect-[1.586] w-full rounded-lg" />
          <Skeleton className="h-3 w-3/4" />
          <Skeleton className="h-3 w-1/2" />
        </div>
      ))}
    </div>
  );
}

interface CardArtGridProps {
  cards: CatalogCard[];
  selectedCardId: string | null;
  onChoose: (cardId: string) => void;
}

function CardArtGrid({ cards, selectedCardId, onChoose }: CardArtGridProps) {
  return (
    <ul className="grid grid-cols-2 gap-2" aria-label="Matching cards">
      {cards.map((card) => (
        <li key={card.id}>
          <button
            type="button"
            aria-pressed={card.id === selectedCardId}
            className={cn(
              "flex w-full flex-col gap-1.5 rounded-2xl bg-card p-2 text-left transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:bg-fill",
              card.id === selectedCardId ? "ring-2 ring-primary" : null,
            )}
            onClick={() => {
              onChoose(card.id);
            }}
          >
            <img
              src={card.imageUrl}
              alt=""
              loading="lazy"
              className="aspect-[1.586] w-full rounded-lg object-contain"
            />
            <span className="line-clamp-2 type-footnote font-semibold">{card.name}</span>
            {card.issuer === null ? null : (
              <span className="type-caption1 text-muted-foreground">{card.issuer}</span>
            )}
          </button>
        </li>
      ))}
    </ul>
  );
}
