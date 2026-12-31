import type { Page } from "@/lib/spotify/models";

const requestsAtOnce = 4;

interface PageRequest {
  offset: number;
  signal: AbortSignal;
}

interface EveryPageOptions<Item> {
  load: (request: PageRequest) => Promise<Page<Item>>;
  signal: AbortSignal;
  first?: Page<Item>;
}

export async function loadEveryPage<Item>({
  load,
  signal,
  first,
}: EveryPageOptions<Item>): Promise<Item[]> {
  const start = first ?? (await load({ offset: 0, signal }));
  const size = start.nextOffset ?? start.total;
  const offsets =
    size === 0
      ? []
      : Array.from(
          { length: Math.ceil(start.total / size) - 1 },
          (_value, index) => (index + 1) * size,
        );
  const pages = new Map([[0, start]]);
  const loadNext = async (): Promise<void> => {
    const offset = offsets.shift();

    if (offset !== undefined) {
      pages.set(offset, await load({ offset, signal }));
      await loadNext();
    }
  };

  await Promise.all(Array.from({ length: requestsAtOnce }, loadNext));

  return [...pages].toSorted(([left], [right]) => left - right).flatMap(([, { items }]) => items);
}
