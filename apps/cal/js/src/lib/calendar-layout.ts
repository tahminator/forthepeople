export const HOUR_HEIGHT = 56;

export const MIN_EVENT_MINUTES = 20;

export interface TimedItem<Item> {
  item: Item;
  start: number;
  end: number;
}

export interface TimedPlacement<Item> extends TimedItem<Item> {
  column: number;
  columns: number;
}

export interface SpanItem<Item> {
  item: Item;
  first: number;
  last: number;
}

export interface SpanPlacement<Item> extends SpanItem<Item> {
  row: number;
}

interface ClusterSlot<Item> {
  entry: TimedItem<Item>;
  column: number;
  cluster: number;
}

function firstFreeColumn(ends: number[], start: number): number {
  const free = ends.findIndex((end) => end <= start);

  return free === -1 ? ends.length : free;
}

interface ClusterState<Item> {
  slots: ClusterSlot<Item>[];
  clusterColumns: number[];
  columnEnds: number[];
  clusterEnd: number;
}

function placeEntry<Item>(state: ClusterState<Item>, entry: TimedItem<Item>, minMinutes: number) {
  const end = Math.max(entry.end, entry.start + minMinutes);

  if (entry.start >= state.clusterEnd) {
    state.columnEnds = [];
    state.clusterColumns.push(0);
    state.clusterEnd = end;
  } else {
    state.clusterEnd = Math.max(state.clusterEnd, end);
  }

  const column = firstFreeColumn(state.columnEnds, entry.start);
  const cluster = state.clusterColumns.length - 1;

  state.columnEnds[column] = end;
  state.clusterColumns[cluster] = state.columnEnds.length;
  state.slots.push({ entry, column, cluster });
}

function assignClusters<Item>(
  sorted: readonly TimedItem<Item>[],
  minMinutes: number,
): { slots: ClusterSlot<Item>[]; clusterColumns: number[] } {
  const state: ClusterState<Item> = {
    slots: [],
    clusterColumns: [],
    columnEnds: [],
    clusterEnd: Number.NEGATIVE_INFINITY,
  };

  for (const entry of sorted) {
    placeEntry(state, entry, minMinutes);
  }

  return { slots: state.slots, clusterColumns: state.clusterColumns };
}

export function layoutTimed<Item>(
  items: readonly TimedItem<Item>[],
  minMinutes = MIN_EVENT_MINUTES,
): TimedPlacement<Item>[] {
  const sorted = items.toSorted((left, right) => left.start - right.start || right.end - left.end);
  const { slots, clusterColumns } = assignClusters(sorted, minMinutes);

  return slots.map((slot) => ({
    item: slot.entry.item,
    start: slot.entry.start,
    end: slot.entry.end,
    column: slot.column,
    columns: clusterColumns[slot.cluster] ?? 1,
  }));
}

export function layoutSpans<Item>(items: readonly SpanItem<Item>[]): SpanPlacement<Item>[] {
  const sorted = items.toSorted(
    (left, right) => left.first - right.first || right.last - left.last,
  );
  const rowEnds: number[] = [];

  return sorted.map((entry) => {
    const free = rowEnds.findIndex((end) => end < entry.first);
    const row = free === -1 ? rowEnds.length : free;

    rowEnds[row] = entry.last;

    return { item: entry.item, first: entry.first, last: entry.last, row };
  });
}

export function minutesToPx(minutes: number, hourHeight = HOUR_HEIGHT): number {
  return (minutes / 60) * hourHeight;
}

export function minutesToOffset(minutes: number): string {
  return `calc(var(--hour-height) * ${minutes / 60})`;
}

export function hourHeightValue(hourHeight = HOUR_HEIGHT): string {
  return `calc(${hourHeight}px * var(--grid-zoom, 1) * var(--type-scale))`;
}
