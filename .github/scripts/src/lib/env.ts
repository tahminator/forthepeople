import type { App } from "./consts";

export function parseCiEnv<const T extends readonly string[]>(names: T): Record<T[number], string> {
  const result = {} as Record<T[number], string>;
  const missing: string[] = [];

  for (const name of names) {
    const value = process.env[name];

    if (value === undefined || value.length === 0) {
      missing.push(name);
    } else {
      result[name as T[number]] = value;
    }
  }

  if (missing.length > 0) {
    throw new Error(`Missing required CI environment variables: ${missing.join(", ")}`);
  }

  return result;
}

export function productionDatabaseUrl(app: App): string {
  const {
    PRODUCTION_MIGRATION_DATABASE_HOST,
    PRODUCTION_MIGRATION_DATABASE_PORT,
    PRODUCTION_MIGRATION_DATABASE_USERNAME,
    PRODUCTION_MIGRATION_DATABASE_PASSWORD,
  } = parseCiEnv([
    "PRODUCTION_MIGRATION_DATABASE_HOST",
    "PRODUCTION_MIGRATION_DATABASE_PORT",
    "PRODUCTION_MIGRATION_DATABASE_USERNAME",
    "PRODUCTION_MIGRATION_DATABASE_PASSWORD",
  ]);
  const url = new URL(`postgres://${PRODUCTION_MIGRATION_DATABASE_HOST}`);

  url.port = PRODUCTION_MIGRATION_DATABASE_PORT;
  url.username = PRODUCTION_MIGRATION_DATABASE_USERNAME;
  url.password = PRODUCTION_MIGRATION_DATABASE_PASSWORD;
  url.pathname = `/${app}`;

  return url.toString();
}
