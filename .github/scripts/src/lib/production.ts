import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

import type { GitHubClient } from "@tahminator/pipeline";
import { $ } from "bun";

import {
  type AppConfig,
  GITHUB_OWNER,
  GITHUB_REPOSITORY,
  K8S_MANIFESTS_REPOSITORY,
} from "./consts";

export type TryState = {
  tried: string;
  revertTo: string;
  revertSchemaVersion: number | null;
  triedSchemaVersion: number | null;
};

function prMessageKey({ app }: AppConfig) {
  return `${app}-production-try`;
}

function tryStateMarker({ app }: AppConfig, json: string) {
  return `<!-- ${app}-try-state:${json} -->`;
}

export async function deployToProduction(
  ghClient: GitHubClient,
  { dockerImage, kustomizationFilePath }: AppConfig,
  tag: string,
) {
  await ghClient.updateK8sTagWithPR({
    manifestRepo: [GITHUB_OWNER, K8S_MANIFESTS_REPOSITORY],
    originRepo: [GITHUB_OWNER, GITHUB_REPOSITORY],
    kustomizationFilePath,
    imageName: dockerImage,
    newTag: tag,
    environment: "production",
  });
}

/**
 * Reads the tag production runs right now from the manifests repository.
 * TODO: Move this tag reading to pipeline library
 */
export async function readProductionTag({
  dockerImage,
  kustomizationFilePath,
}: AppConfig): Promise<string> {
  const dir = await mkdtemp(join(tmpdir(), `${K8S_MANIFESTS_REPOSITORY}-`));

  try {
    await $`git clone --quiet --depth=1 --filter=blob:none --no-checkout https://github.com/${GITHUB_OWNER}/${K8S_MANIFESTS_REPOSITORY}.git ${dir}`;

    const { images } = Bun.YAML.parse(
      await $`git -C ${dir} show HEAD:${kustomizationFilePath}`.text(),
    ) as { images?: { name: string; newTag?: unknown }[] };

    const tag = images?.find((image) => image.name === dockerImage)?.newTag;
    if (typeof tag !== "string") {
      throw new Error(
        `Expected a string ${dockerImage} newTag in ${kustomizationFilePath}, got ${JSON.stringify(tag)}`,
      );
    }
    return tag;
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
}

export async function readTryState(
  ghClient: GitHubClient,
  config: AppConfig,
  prId: number,
): Promise<TryState | undefined> {
  const comment = await ghClient.getPrMessage({
    prId,
    owner: GITHUB_OWNER,
    repository: GITHUB_REPOSITORY,
    key: prMessageKey(config),
  });

  const json = comment?.body?.match(new RegExp(tryStateMarker(config, "(.+?)")))?.[1];
  if (json === undefined) {
    return undefined;
  }

  const state = JSON.parse(json);
  if (
    typeof state?.tried !== "string" ||
    typeof state?.revertTo !== "string" ||
    (typeof state?.revertSchemaVersion !== "number" && state?.revertSchemaVersion !== null) ||
    (typeof state?.triedSchemaVersion !== "number" && state?.triedSchemaVersion !== null)
  ) {
    throw new Error(`Malformed ${config.app} /try state on PR #${prId}: ${json}`);
  }
  return {
    tried: state.tried,
    revertTo: state.revertTo,
    revertSchemaVersion: state.revertSchemaVersion,
    triedSchemaVersion: state.triedSchemaVersion,
  };
}

/**
 * Upserts this PR's production comment for the app. `state` is embedded as a hidden marker for
 * `/revert`; omitting it clears whatever the comment previously recorded.
 */
export async function reportToPr(
  ghClient: GitHubClient,
  config: AppConfig,
  prId: number,
  message: string,
  state?: TryState,
) {
  await ghClient.sendPrMessage({
    prId,
    owner: GITHUB_OWNER,
    repository: GITHUB_REPOSITORY,
    message: state ? `${message}\n\n${tryStateMarker(config, JSON.stringify(state))}` : message,
    key: prMessageKey(config),
  });
}
