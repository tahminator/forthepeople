import { SQL } from "bun";

/**
 * Tables the shared Go packages read and write, with the columns they use; `undefined` covers every
 * column. Apps add their own `users` columns, which are left out along with their indexes and
 * constraints.
 */
const SHARED_TABLES: Record<string, readonly string[] | undefined> = {
  users: ["id", "email", "google_sub", "name", "is_admin", "terms_accepted_at", "created_at"],
  sessions: undefined,
  rate_limits: undefined,
  push_subscriptions: undefined,
  oauth_clients: undefined,
  oauth_grants: undefined,
  oauth_authorizations: undefined,
  oauth_tokens: undefined,
  sso_applied_events: undefined,
};

type TableSchema = {
  columns: Record<string, string>;
  indexes: Record<string, string>;
  constraints: Record<string, string>;
};

export type SharedSchema = Record<string, TableSchema>;

type ColumnRow = {
  table_name: string;
  column_name: string;
  data_type: string;
  udt_name: string;
  is_nullable: "YES" | "NO";
  column_default: string | null;
};

type DefinitionRow = {
  table_name: string;
  name: string;
  definition: string;
  columns: string[];
};

/** The table's rows that only touch shared columns, as `name: definition` sorted by name. */
function sharedDefinitions(table: string, rows: DefinitionRow[]) {
  const shared = SHARED_TABLES[table];

  return Object.fromEntries(
    rows
      .filter(
        (row) =>
          row.table_name === table &&
          (shared === undefined || row.columns.every((column) => shared.includes(column))),
      )
      .map((row): [string, string] => [row.name, row.definition])
      .toSorted(([a], [b]) => a.localeCompare(b)),
  );
}

export async function readSharedSchema(databaseUrl: string): Promise<SharedSchema> {
  const sql = new SQL(databaseUrl);
  const tables = Object.keys(SHARED_TABLES);

  try {
    const [columns, indexes, constraints] = await Promise.all([
      sql<ColumnRow[]>`
        SELECT table_name, column_name, data_type, udt_name, is_nullable, column_default
        FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name IN ${sql(tables)}
      `,
      sql<DefinitionRow[]>`
        SELECT t.relname AS table_name, c.relname AS name, pg_get_indexdef(i.indexrelid) AS definition,
          ARRAY(
            SELECT a.attname::text FROM pg_attribute a
            WHERE a.attrelid = i.indrelid AND a.attnum > 0 AND (
              a.attnum = ANY(i.indkey::int2[]) OR a.attnum IN (
                SELECT d.refobjsubid FROM pg_depend d
                WHERE d.classid = 'pg_class'::regclass AND d.objid = i.indexrelid
                  AND d.refclassid = 'pg_class'::regclass AND d.refobjid = i.indrelid
              )
            )
          ) AS columns
        FROM pg_index i
        JOIN pg_class c ON c.oid = i.indexrelid
        JOIN pg_class t ON t.oid = i.indrelid
        JOIN pg_namespace n ON n.oid = t.relnamespace
        WHERE n.nspname = 'public' AND t.relname IN ${sql(tables)}
      `,
      sql<DefinitionRow[]>`
        SELECT t.relname AS table_name, con.conname AS name, pg_get_constraintdef(con.oid) AS definition,
          ARRAY(
            SELECT a.attname::text FROM pg_attribute a
            WHERE a.attrelid = con.conrelid AND a.attnum = ANY(con.conkey)
          ) AS columns
        FROM pg_constraint con
        JOIN pg_class t ON t.oid = con.conrelid
        JOIN pg_namespace n ON n.oid = t.relnamespace
        WHERE n.nspname = 'public' AND t.relname IN ${sql(tables)}
      `,
    ]);

    const columnDefinitions = columns.map((row) => ({
      table_name: row.table_name,
      name: row.column_name,
      definition: describeColumn(row),
      columns: [row.column_name],
    }));

    return Object.fromEntries(
      tables.map((table) => [
        table,
        {
          columns: sharedDefinitions(table, columnDefinitions),
          indexes: sharedDefinitions(table, indexes),
          constraints: sharedDefinitions(table, constraints),
        },
      ]),
    );
  } finally {
    await sql.close();
  }
}

function describeColumn({ data_type, udt_name, is_nullable, column_default }: ColumnRow) {
  const type = data_type === "ARRAY" || data_type === "USER-DEFINED" ? udt_name : data_type;

  return [
    type,
    is_nullable === "NO" ? "NOT NULL" : undefined,
    column_default === null ? undefined : `DEFAULT ${column_default}`,
  ]
    .filter((part) => part !== undefined)
    .join(" ");
}

function flatten(schema: SharedSchema) {
  return new Map(
    Object.entries(schema).flatMap(([table, kinds]) =>
      Object.entries(kinds).flatMap(([kind, entries]) =>
        Object.entries(entries).map(([name, value]) => [`${table}.${kind}.${name}`, value]),
      ),
    ),
  );
}

/** Each difference as `- <key>: <expected>` and `+ <key>: <actual>` lines; empty when they match. */
export function diffSharedSchema(expected: SharedSchema, actual: SharedSchema): string[] {
  const expectedEntries = flatten(expected);
  const actualEntries = flatten(actual);
  const keys = [...new Set([...expectedEntries.keys(), ...actualEntries.keys()])].toSorted();

  return keys.flatMap((key) => {
    const want = expectedEntries.get(key);
    const got = actualEntries.get(key);
    if (want === got) {
      return [];
    }

    return [
      ...(want === undefined ? [] : [`- ${key}: ${want}`]),
      ...(got === undefined ? [] : [`+ ${key}: ${got}`]),
    ];
  });
}
