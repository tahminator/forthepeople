import { Utils } from "@tahminator/pipeline";

import type { App } from "./consts";

export function productionDatabaseUrl(app: App): string {
  const {
    PRODUCTION_MIGRATION_DATABASE_HOST,
    PRODUCTION_MIGRATION_DATABASE_PORT,
    PRODUCTION_MIGRATION_DATABASE_USERNAME,
    PRODUCTION_MIGRATION_DATABASE_PASSWORD,
  } = Utils.requiredEnv([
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
