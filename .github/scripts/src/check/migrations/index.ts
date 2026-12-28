import { type GitChangedFile, GitClient, Utils } from "@tahminator/pipeline";
import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { APPS, appConfig, appOption } from "../../lib/consts";
import { checkDataPreservation } from "../../lib/data-preservation";

const { app, base } = await yargs(hideBin(process.argv))
  .option("app", appOption)
  .option("base", {
    type: "string",
    describe:
      "Commit the pull request is compared against, usually the merge commit's first parent",
    demandOption: true,
  })
  .strict()
  .parse();

const { migrationsDir } = appConfig(app);
const MIGRATION_PATTERN = new RegExp(`^${migrationsDir}/(\\d{6})_([a-z0-9_]+)\\.(up|down)\\.sql$`);
const SEED_DIR = `${migrationsDir}/seed`;
const SHARED_SCHEMA = ".github/scripts/src/test/migrations/shared-schema.json";

function isMigration(path: string) {
  return MIGRATION_PATTERN.test(path);
}

function isDatabaseFile(path: string) {
  return (
    path === SHARED_SCHEMA ||
    APPS.some((other) => path.startsWith(`${appConfig(other).migrationsDir}/`))
  );
}

function changedPaths({ path, oldPath }: GitChangedFile) {
  return oldPath === undefined ? [path] : [oldPath, path];
}

function describeChange(change: GitChangedFile) {
  return changedPaths(change).join(" -> ");
}

async function listMigrations(ref: string) {
  const output = await $`git ls-tree --name-only ${ref} ${migrationsDir}/`.text();

  return output.split("\n").filter((path) => path.length > 0 && path !== SEED_DIR);
}

function checkSeparation(changes: GitChangedFile[], baseMigrations: string[]) {
  const errors: string[] = [];
  const migrations = changes.filter((change) => changedPaths(change).some(isMigration));

  if (migrations.length === 0 || baseMigrations.length === 0) {
    return errors;
  }

  const others = changes.filter((change) => !changedPaths(change).every(isDatabaseFile));
  if (others.length > 0) {
    errors.push(
      `This PR changes ${app} migrations, so it must be a DB-only PR. Move these files to a separate PR:\n${others.map((change) => `  - ${describeChange(change)}`).join("\n")}`,
    );
  }

  const rewritten = migrations.filter(({ status }) => status !== "A");
  if (rewritten.length > 0) {
    errors.push(
      `Migrations on main may already be applied in production and must not change. Add a new migration instead of changing:\n${rewritten.map((change) => `  - ${change.status} ${describeChange(change)}`).join("\n")}`,
    );
  }

  return errors;
}

function checkNumbering(paths: string[]) {
  const errors: string[] = [];
  const names = new Map<number, Set<string>>();
  const directions = new Map<string, Set<string>>();

  for (const path of paths) {
    const match = MIGRATION_PATTERN.exec(path);
    if (match === null) {
      errors.push(
        `${path} is not a migration file named NNNNNN_name.up.sql or NNNNNN_name.down.sql.`,
      );
      continue;
    }

    const [, digits = "", name = "", direction = ""] = match;
    const version = Number(digits);
    const key = `${digits}_${name}`;

    names.set(version, (names.get(version) ?? new Set()).add(name));
    directions.set(key, (directions.get(key) ?? new Set()).add(direction));
  }

  for (const [version, versionNames] of names) {
    if (versionNames.size > 1) {
      errors.push(
        `Migration version ${version} is used more than once (${[...versionNames].join(", ")}). Rebase onto main and renumber yours after the latest migration.`,
      );
    }
  }

  for (const [key, keyDirections] of directions) {
    if (!keyDirections.has("up") || !keyDirections.has("down")) {
      errors.push(`${migrationsDir}/${key} needs both an up and a down file.`);
    }
  }

  const versions = [...names.keys()].toSorted((left, right) => left - right);
  const gap = versions.findIndex((version, index) => version !== index + 1);
  if (gap !== -1) {
    errors.push(
      `Migration versions must run 1, 2, 3 and so on without gaps, but version ${gap + 1} is missing.`,
    );
  }

  return errors;
}

async function checkAddedMigrations(changes: GitChangedFile[]) {
  const errors: string[] = [];
  const added = changes.filter(
    ({ path, status }) => status === "A" && MIGRATION_PATTERN.exec(path)?.[3] === "up",
  );

  for (const { path } of added) {
    const { violations, reasons } = checkDataPreservation(path, await Bun.file(path).text());
    errors.push(...violations);

    for (const reason of reasons) {
      console.log(`::notice file=${path},title=Data change::${reason}`);
      console.log(`${path} changes production data on purpose: ${reason}`);
    }
  }

  return errors;
}

async function main() {
  const changes = Utils.required(await GitClient.create().changedFilesWithStatus({ base }));
  const baseMigrations = await listMigrations(base);
  const errors = [
    ...checkSeparation(changes, baseMigrations),
    ...checkNumbering(await listMigrations("HEAD")),
    ...(await checkAddedMigrations(changes)),
  ];

  if (errors.length > 0) {
    throw new Error(
      `Database migration rules for ${app} failed. See STYLEGUIDE.md "Database changes".\n\n${errors.join("\n\n")}`,
    );
  }

  console.log(`Database migration rules for ${app} passed.`);
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
