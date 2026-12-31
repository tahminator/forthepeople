import { useLayoutEffect, useState } from "react";
import type { RefObject } from "react";

const step = 10;
const spareRows = 20;
const firstRows = 30;
const usualRowHeight = 60;

interface RowRange {
  first: number;
  last: number;
  rowHeight: number;
}

interface VisibleRows {
  first: number;
  last: number;
  before: number;
  after: number;
}

const initialRange: RowRange = { first: 0, last: firstRows, rowHeight: usualRowHeight };

function measure(list: Element, current: RowRange): RowRange {
  const top = -list.getBoundingClientRect().top;
  const measured = list.children.item(1)?.getBoundingClientRect().height ?? 0;
  const rowHeight = measured > 0 ? measured : current.rowHeight;
  const first = Math.floor((top / rowHeight - spareRows) / step) * step;
  const last = Math.ceil(((top + globalThis.innerHeight) / rowHeight + spareRows) / step) * step;
  const next = { first: Math.max(0, first), last: Math.max(firstRows, last), rowHeight };

  return next.first === current.first &&
    next.last === current.last &&
    next.rowHeight === current.rowHeight
    ? current
    : next;
}

export function useVisibleRows(ref: RefObject<HTMLElement | null>, count: number): VisibleRows {
  const [range, setRange] = useState(initialRange);
  const long = count > firstRows;

  useLayoutEffect(() => {
    const list = ref.current?.querySelector("ul") ?? null;

    if (!long || list === null) {
      return () => {};
    }

    const update = () => {
      setRange((current) => measure(list, current));
    };

    update();
    document.addEventListener("scroll", update, { capture: true, passive: true });
    globalThis.addEventListener("resize", update);

    return () => {
      document.removeEventListener("scroll", update, { capture: true });
      globalThis.removeEventListener("resize", update);
    };
  }, [ref, long]);

  const last = long ? Math.min(count, range.last) : count;
  const first = long ? Math.min(range.first, Math.max(0, last - firstRows)) : 0;

  return {
    first,
    last,
    before: first * range.rowHeight,
    after: (count - last) * range.rowHeight,
  };
}
