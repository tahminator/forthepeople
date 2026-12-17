import { DockerClient, type Environment, GitHubClient, Utils } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appConfig, appOption, DOCKER_HUB_USERNAME, shortSha, stagingTag } from "../lib/consts";

const { app, environment, sha, prId } = await yargs(hideBin(process.argv))
  .option("app", appOption)
  .option("environment", {
    choices: ["staging", "production"] satisfies Environment[],
    describe: "staging images are tagged staging-<sha>; production are <sha>",
    demandOption: true,
  })
  .option("sha", {
    type: "string",
    describe: "Full commit SHA the image is built from",
    demandOption: true,
  })
  .option("prId", {
    type: "string",
    describe: "Pull request to comment the pushed tags on; empty skips it",
    default: "",
  })
  .strict()
  .parse();

async function main() {
  const { dockerfile, dockerImage, dockerRepository } = appConfig(app);
  const { DOCKER_HUB_PAT } = Utils.requiredEnv(["DOCKER_HUB_PAT"]);
  const ghClient = prId ? await GitHubClient.createWithGithubAppTokenFromEnv() : undefined;

  const tags =
    environment === "staging" ? [stagingTag(sha), `sha-${sha}`] : [shortSha(sha), `sha-${sha}`];

  const goMod = await Bun.file("go.mod").text();
  const { devEngines, packageManager } = await Bun.file("package.json").json();

  await using dockerClient = await DockerClient.create(DOCKER_HUB_USERNAME, DOCKER_HUB_PAT);

  await dockerClient.buildImage({
    dockerRepository,
    dockerFileLocation: dockerfile,
    tags,
    platforms: ["linux/amd64"],
    buildArgs: {
      GO_VERSION: goMod.match(/^go (\S+)$/m)![1],
      NODE_VERSION: devEngines.runtime.version,
      PNPM_VERSION: packageManager.split("@")[1].split("+")[0],
    },
  });

  if (ghClient) {
    await ghClient.sendPrMessage({
      prId: Number(prId),
      message: `The ${app} image has been uploaded to https://hub.docker.com/r/${dockerImage}/tags under the following tags:

${tags.map((t) => `- \`${dockerRepository}:${t}\``).join("\n")}

Comment \`/try app=${app}\` to deploy \`${stagingTag(sha)}\` to production, then \`/revert app=${app}\` to restore the image it replaced.
`,
      key: `${app}-build-image`,
    });
  }
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
