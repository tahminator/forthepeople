import type { GitHubClient } from "@tahminator/pipeline";
import { z } from "zod";

import {
  type AppConfig,
  GITHUB_OWNER,
  GITHUB_REPOSITORY,
  K8S_MANIFESTS_REPOSITORY,
} from "./consts";

const tryStateSchema = z.object({
  tried: z.string(),
  revertTo: z.string(),
  revertSchemaVersion: z.number().nullable(),
  triedSchemaVersion: z.number().nullable(),
});

export type TryState = z.infer<typeof tryStateSchema>;

function prMessageKey({ app }: AppConfig) {
  return `${app}-production-try`;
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

export async function readProductionTag(
  ghClient: GitHubClient,
  { dockerImage, kustomizationFilePath }: AppConfig,
): Promise<string> {
  return ghClient.getK8sTag({
    manifestRepo: [GITHUB_OWNER, K8S_MANIFESTS_REPOSITORY],
    kustomizationFilePath,
    imageName: dockerImage,
  });
}

export async function readTryState(
  ghClient: GitHubClient,
  config: AppConfig,
  prId: number,
): Promise<TryState | null> {
  return ghClient.getPrMessageData({ prId, key: prMessageKey(config), schema: tryStateSchema });
}

/**
 * Upserts this PR's production comment for the app. `state` is stored in the comment for
 * `/revert`; omitting it clears whatever the comment previously recorded.
 */
export async function reportToPr(
  ghClient: GitHubClient,
  config: AppConfig,
  prId: number,
  message: string,
  state?: TryState | null,
) {
  await ghClient.sendPrMessage({
    prId,
    message,
    key: prMessageKey(config),
    data: state ?? null,
  });
}
