export interface LyricLine {
  startMs: number;
  text: string;
}

const timestamp = /\[(?<minutes>\d+):(?<seconds>\d{1,2}(?:\.\d+)?)\]/gu;

function toMs(groups: Record<string, string> | undefined): number {
  return Math.round(
    (Number(groups?.["minutes"] ?? 0) * 60 + Number(groups?.["seconds"] ?? 0)) * 1000,
  );
}

function withoutEdges(lines: LyricLine[]): LyricLine[] {
  const first = lines.findIndex(({ text }) => text !== "");
  const last = lines.findLastIndex(({ text }) => text !== "");

  return first === -1 ? [] : lines.slice(first, last + 1);
}

export function parseTimedLines(source: string): LyricLine[] {
  const lines = source.split("\n").flatMap((line) => {
    const text = line.replaceAll(timestamp, "").trim();

    return [...line.matchAll(timestamp)].map(({ groups }) => ({ startMs: toMs(groups), text }));
  });

  return withoutEdges(lines.toSorted((left, right) => left.startMs - right.startMs));
}

export function lineAt(lines: LyricLine[], positionMs: number): number {
  return lines.findLastIndex(({ startMs }) => startMs <= positionMs);
}
