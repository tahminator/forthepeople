import type { MigrateClient, MigrateVersion } from "@tahminator/pipeline";
import { $ } from "bun";

import type { AppConfig } from "./consts";

export function describeSchemaVersion({ version }: MigrateVersion) {
  return version === null ? "no migrations" : `version ${version}`;
}

// migrate's output can name the database server, and these errors are reported on the public PR
export async function readSchemaVersion(migrate: MigrateClient): Promise<MigrateVersion> {
  try {
    return await migrate.version();
  } catch (cause) {
    throw new Error("Reading the production schema version failed.", { cause });
  }
}

export async function migrateUp({ app }: AppConfig, databaseUrl: string) {
  const { exitCode } = await $`just ${app} migrate`
    .env({ ...process.env, DATABASE_URL: databaseUrl })
    .nothrow();

  if (exitCode !== 0) {
    throw new Error(
      `Migrating the production database failed with exit code ${exitCode}, so nothing was deployed. The database may be left dirty at a partially applied migration.`,
    );
  }
}

export async function migrateDown(migrate: MigrateClient, targetVersion: number) {
  try {
    await migrate.goto(targetVersion);
  } catch (cause) {
    throw new Error(
      "Rolling back the production database failed. The database may be left dirty at a partially applied migration.",
      { cause },
    );
  }
}
