import { describe, expect, test } from "bun:test";

import { checkDataPreservation, dataChangeReasons } from "./data-preservation";

const PATH = "apps/cal/db/000019_x.up.sql";

describe("checkDataPreservation", () => {
  const blocked: [string, string][] = [
    ["DROP TABLE", "DROP TABLE IF EXISTS sessions;"],
    ["DROP COLUMN", "ALTER TABLE users DROP COLUMN IF EXISTS name;"],
    ["DROP SCHEMA", "drop schema public;"],
    ["DROP ... CASCADE", "DROP TYPE mood CASCADE;"],
    ["TRUNCATE", "TRUNCATE oauth_tokens;"],
    ["DELETE", "DELETE FROM sessions WHERE auth_session_id IS NULL;"],
    ["UPDATE", "UPDATE users SET is_admin = false;"],
    ["UPDATE with an alias", 'UPDATE public."users" AS u SET name = NULL;'],
    ["a column type change", "ALTER TABLE events ALTER COLUMN title TYPE varchar(10);"],
    ["SET DATA TYPE", "ALTER TABLE events ALTER COLUMN title SET DATA TYPE int;"],
    ["across lines", "DELETE\n  FROM sessions;"],
  ];

  test.each(blocked)("blocks %s without a marker", (_, sql) => {
    const result = checkDataPreservation(PATH, sql);

    expect(result.violations).toHaveLength(1);
    expect(result.violations[0]).toContain(PATH);
    expect(result.reasons).toEqual([]);
  });

  const allowed: [string, string][] = [
    ["a new table", "CREATE TABLE IF NOT EXISTS links (id uuid PRIMARY KEY);"],
    ["a new column", "ALTER TABLE sessions ADD COLUMN IF NOT EXISTS auth_session_id uuid;"],
    [
      "a cascading foreign key",
      "CREATE TABLE a (user_id uuid REFERENCES users (id) ON DELETE CASCADE ON UPDATE CASCADE);",
    ],
    ["an index", "CREATE INDEX IF NOT EXISTS sessions_auth ON sessions (auth_session_id);"],
    ["destructive words in a string", "INSERT INTO notes (body) VALUES ('please DELETE FROM x');"],
    ["an updated_at column", "ALTER TABLE users ADD COLUMN updated_at timestamptz;"],
  ];

  test.each(allowed)("allows %s", (_, sql) => {
    expect(checkDataPreservation(PATH, sql)).toEqual({ violations: [], reasons: [] });
  });

  test("the marker opts out and carries the reason", () => {
    const sql =
      "-- data-change: sessions from before single sign-on can't end through auth\nDELETE FROM sessions WHERE auth_session_id IS NULL;";

    expect(checkDataPreservation(PATH, sql)).toEqual({
      violations: [],
      reasons: ["sessions from before single sign-on can't end through auth"],
    });
  });

  test("a marker without a reason is refused", () => {
    const result = checkDataPreservation(PATH, "-- data-change:\nTRUNCATE sessions;");

    expect(result.violations).toHaveLength(1);
    expect(result.violations[0]).toContain("without a reason");
  });

  test("a marker inside a statement's string doesn't count", () => {
    const result = checkDataPreservation(
      PATH,
      "DELETE FROM notes WHERE body = '\n-- data-change: nope\n';",
    );

    expect(result.violations).toHaveLength(1);
  });
});

describe("dataChangeReasons", () => {
  test("reads every marker line", () => {
    expect(dataChangeReasons("-- data-change: one\nSELECT 1;\n  -- DATA-CHANGE: two")).toEqual([
      "one",
      "two",
    ]);
  });
});
