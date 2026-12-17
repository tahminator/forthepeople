export const GITHUB_OWNER = "tahminator";
export const GITHUB_REPOSITORY = "forthepeople";
export const K8S_MANIFESTS_REPOSITORY = "k8s-personal";
export const DOCKER_HUB_USERNAME = "tahminator";
export const STAGING_TAG_PREFIX = "staging-";
export const IMAGE_WAIT_INTERVAL_MS = 15_000;
export const IMAGE_WAIT_ATTEMPTS = 120;

export const APPS = ["cal", "eml", "fin"] as const;
export type App = (typeof APPS)[number];

/**
 * `lastStandaloneVersion` is the newest release tag of the app's repository before the monorepo,
 * so `<app>-<semver>` release tags keep counting up from it.
 */
const APP_CONFIG = {
  cal: { lastStandaloneVersion: "1.0.12" },
  eml: { lastStandaloneVersion: "1.0.28" },
  fin: { lastStandaloneVersion: "1.0.97" },
} satisfies Record<App, { lastStandaloneVersion: string }>;

export type AppConfig = {
  app: App;
  dir: string;
  migrationsDir: string;
  dockerfile: string;
  dockerRepository: string;
  dockerImage: string;
  kustomizationFilePath: string;
  productionDatabaseUrlEnv: string;
  lastStandaloneVersion: string;
};

export function appConfig(app: App): AppConfig {
  const dir = `apps/${app}`;

  return {
    app,
    dir,
    migrationsDir: `${dir}/db`,
    dockerfile: `${dir}/infra/Dockerfile`,
    dockerRepository: app,
    dockerImage: `${DOCKER_HUB_USERNAME}/${app}`,
    kustomizationFilePath: `base/production/${app}/kustomization.yaml`,
    productionDatabaseUrlEnv: `${app.toUpperCase()}_PRODUCTION_MIGRATION_DATABASE_URL`,
    lastStandaloneVersion: APP_CONFIG[app].lastStandaloneVersion,
  };
}

export const appOption = {
  choices: APPS,
  describe: "App in apps/<app>",
  demandOption: true,
} as const;

export function releaseTag(app: App, version: string) {
  return `${app}-${version}`;
}

export function parseReleaseTag(tag: string): { app: App; version: string } {
  const match = /^([a-z]+)-(\d+\.\d+\.\d+)$/.exec(tag);
  const app = APPS.find((candidate) => candidate === match?.[1]);
  if (match?.[2] === undefined || app === undefined) {
    throw new Error(
      `Expected a release tag named <app>-<major>.<minor>.<patch> with app one of ${APPS.join(", ")}, got "${tag}"`,
    );
  }

  return { app, version: match[2] };
}

export function shortSha(sha: string) {
  if (!/^[0-9a-f]{40}$/.test(sha)) {
    throw new Error(`Expected a full commit SHA, got "${sha}"`);
  }
  return sha.slice(0, 7);
}

export function stagingTag(sha: string) {
  return `${STAGING_TAG_PREFIX}${shortSha(sha)}`;
}
