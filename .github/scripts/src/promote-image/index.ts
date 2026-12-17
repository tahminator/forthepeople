import { DockerClient, Utils } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import {
  appConfig,
  DOCKER_HUB_USERNAME,
  IMAGE_WAIT_ATTEMPTS,
  IMAGE_WAIT_INTERVAL_MS,
  parseReleaseTag,
  shortSha,
} from "../lib/consts";

const { releaseTag, sha } = await yargs(hideBin(process.argv))
  .option("releaseTag", {
    type: "string",
    describe: "Release tag naming the app and version, for example eml-1.2.3",
    demandOption: true,
  })
  .option("sha", {
    type: "string",
    describe:
      "Full SHA of the commit CI built the image from (the tag's parent); waits for CI to push its image",
    demandOption: true,
  })
  .strict()
  .parse();

async function main() {
  const { app, version } = parseReleaseTag(releaseTag);
  const { dockerRepository } = appConfig(app);
  const { DOCKER_HUB_PAT } = Utils.requiredEnv(["DOCKER_HUB_PAT"]);

  const originalTag = shortSha(sha);

  // the tag is created alongside CI's image build, so the image may still be on its way
  try {
    await DockerClient.waitForImageTag({
      namespace: DOCKER_HUB_USERNAME,
      repository: dockerRepository,
      tag: originalTag,
      attempts: IMAGE_WAIT_ATTEMPTS,
      intervalMs: IMAGE_WAIT_INTERVAL_MS,
    });
  } catch (cause) {
    throw new Error(
      `${dockerRepository}:${originalTag} was never pushed; check CI's "Build ${app} production image" job on ${sha}`,
      { cause },
    );
  }

  await using dockerClient = await DockerClient.create(DOCKER_HUB_USERNAME, DOCKER_HUB_PAT);

  await dockerClient.promoteDockerImage({
    originalTag,
    newGithubTags: [version, "latest"],
    repository: dockerRepository,
  });
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
