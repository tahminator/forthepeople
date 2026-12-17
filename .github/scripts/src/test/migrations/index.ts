import path from "node:path";

import { LocalPostgresClient } from "@tahminator/pipeline";
import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appOption } from "../../lib/consts";
import { diffSharedSchema, readSharedSchema, type SharedSchema } from "../../lib/shared-schema";

const SHARED_SCHEMA_PATH = path.relative(
  process.cwd(),
  path.join(import.meta.dir, "shared-schema.json"),
);

const { app, updateSharedSchema } = await yargs(hideBin(process.argv))
  .option("app", appOption)
  .option("updateSharedSchema", {
    type: "boolean",
    describe: `Rewrite  from this app's migrated schema instead of checking against it`,
    default: false,
  })
  .strict()
  .parse();

async function main() {
  await using pgClient = await LocalPostgresClient.create({
    database: app,
    version: 19,
  });

  const { database, host, port, password, user } = pgClient.state;
  const databaseUrl = new URL(`postgresql://${host}:${port}/${database}`);
  databaseUrl.username = user;
  databaseUrl.password = password;
  databaseUrl.searchParams.set("sslmode", "disable");

  await $.env({
    ...process.env,
    DATABASE_URL: databaseUrl.toString(),
  })`just ${app} migrate && just ${app} migrate && just ${app} migrate-down 1 && just ${app} migrate && just ${app} migrate-down -all && just ${app} migrate`;

  const actual = await readSharedSchema(databaseUrl.toString());
  if (updateSharedSchema) {
    await Bun.write(SHARED_SCHEMA_PATH, `${JSON.stringify(actual, null, 2)}\n`);
    console.log(`Wrote ${app}'s shared tables to ${SHARED_SCHEMA_PATH}.`);
    return;
  }

  const expected = (await Bun.file(SHARED_SCHEMA_PATH).json()) as SharedSchema;
  const diff = diffSharedSchema(expected, actual);
  if (diff.length > 0) {
    console.error(diff.join("\n"));
    throw new Error(
      `${app}'s shared tables differ from ${SHARED_SCHEMA_PATH} (- expected, + ${app}). Every app must migrate them to the same schema; if the change is intended for all apps, migrate every app the same way and regenerate it with "bun run .github/scripts/src/test/migrations --app ${app} --updateSharedSchema".`,
    );
  }
  console.log(`${app}'s shared tables match ${SHARED_SCHEMA_PATH}.`);
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
