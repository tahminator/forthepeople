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
import { imageTagExists } from "../lib/docker-hub";
import { parseCiEnv } from "../lib/env";

const { releaseTag, sha } = await yargs(hideBin(process.argv))
  .option("releaseTag", {
    type: "string",
    describe: "Release tag naming the app and version, for example eml-1.2.3",
    demandOption: true,
  })
  .option("sha", {
    type: "string",
    describe: "Full SHA of the tagged commit; waits for CI to push its image",
    demandOption: true,
  })
  .strict()
  .parse();

async function main() {
  const { app, version } = parseReleaseTag(releaseTag);
  const config = appConfig(app);
  const { dockerRepository } = config;
  const { DOCKER_HUB_PAT } = parseCiEnv(["DOCKER_HUB_PAT"]);

  const originalTag = shortSha(sha);

  // the tag is created alongside CI's image build, so the image may still be on its way
  const pushed = await Utils.waitUntil({
    attempts: IMAGE_WAIT_ATTEMPTS,
    intervalMs: IMAGE_WAIT_INTERVAL_MS,
    predicate: async (attempt) => {
      try {
        if (await imageTagExists(config, originalTag)) {
          return true;
        }
        console.log(
          `Waiting for ${dockerRepository}:${originalTag} (${attempt}/${IMAGE_WAIT_ATTEMPTS})`,
        );
      } catch (e) {
        console.warn(e);
      }
      return false;
    },
  });
  if (!pushed) {
    throw new Error(
      `${dockerRepository}:${originalTag} was never pushed; check CI's "Build ${app} production image" job on ${sha}`,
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
