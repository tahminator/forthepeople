import { createAppAuth } from "@octokit/auth-app";
import { Utils } from "@tahminator/pipeline";

import type { App } from "./consts";

/** For the `gh` CLI, where the pipeline has no API. */
export async function githubAppToken(): Promise<string> {
  const {
    _GITHUB_APP_APP_ID: appId,
    _GITHUB_APP_INSTALLATION_ID: installationId,
    _GITHUB_APP_PEM_CONTENT: privateKey,
  } = Utils.requiredEnv([
    "_GITHUB_APP_APP_ID",
    "_GITHUB_APP_INSTALLATION_ID",
    "_GITHUB_APP_PEM_CONTENT",
  ]);

  const { token } = await createAppAuth({ appId, privateKey, installationId })({
    type: "installation",
  });

  return token;
}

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
