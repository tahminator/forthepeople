export const DATA_CHANGE_MARKER = "-- data-change:";

const DESTRUCTIVE: { pattern: RegExp; describe: string }[] = [
  { pattern: /\bdrop\s+table\b/, describe: "DROP TABLE deletes every row of the table" },
  { pattern: /\bdrop\s+column\b/, describe: "DROP COLUMN deletes the column's values" },
  {
    pattern: /\bdrop\s+(schema|database|owned)\b/,
    describe: "DROP SCHEMA, DATABASE or OWNED deletes everything in it",
  },
  {
    pattern: /\bdrop\b[^;]*\bcascade\b/,
    describe: "DROP ... CASCADE also drops what depends on it",
  },
  { pattern: /\btruncate\b/, describe: "TRUNCATE deletes every row" },
  { pattern: /\bdelete\s+from\b/, describe: "DELETE removes rows" },
  {
    pattern: /\bupdate\s+[\w."]+\s+(as\s+\w+\s+)?set\b/,
    describe: "UPDATE rewrites existing rows",
  },
  {
    pattern: /\balter\s+column\s+[\w"]+\s+(set\s+data\s+)?type\b/,
    describe: "ALTER COLUMN ... TYPE can truncate or reject existing values",
  },
];

export type DataPreservationResult = {
  violations: string[];
  reasons: string[];
};

function withoutStrings(sql: string) {
  return sql.replace(/'(?:[^']|'')*'/g, "''");
}

export function stripSql(sql: string) {
  return withoutStrings(sql)
    .replace(/--[^\n]*/g, " ")
    .replace(/\/\*[\s\S]*?\*\//g, " ")
    .toLowerCase();
}

export function dataChangeReasons(sql: string) {
  return withoutStrings(sql)
    .split("\n")
    .map((line) => line.trim())
    .filter((line) => line.toLowerCase().startsWith(DATA_CHANGE_MARKER))
    .map((line) => line.slice(DATA_CHANGE_MARKER.length).trim());
}

export function checkDataPreservation(path: string, sql: string): DataPreservationResult {
  const stripped = stripSql(sql);
  const found = DESTRUCTIVE.filter(({ pattern }) => pattern.test(stripped)).map(
    ({ describe }) => describe,
  );
  const reasons = dataChangeReasons(sql);

  if (reasons.some((reason) => reason.length === 0)) {
    return {
      violations: [`${path} has a "${DATA_CHANGE_MARKER}" marker without a reason.`],
      reasons: [],
    };
  }

  if (found.length === 0 || reasons.length > 0) {
    return { violations: [], reasons };
  }

  return {
    violations: [
      `${path} can delete or rewrite production data:\n${found.map((item) => `    - ${item}`).join("\n")}\n  If that is intended, say why on its own line: ${DATA_CHANGE_MARKER} <reason>`,
    ],
    reasons: [],
  };
}
