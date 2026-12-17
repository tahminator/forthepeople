import { GitHubClient } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appConfig, parseReleaseTag } from "../lib/consts";
import { deployToProduction } from "../lib/production";

const { releaseTag } = await yargs(hideBin(process.argv))
  .option("releaseTag", {
    type: "string",
    describe: "Deploy the app and version named by a release tag, for example eml-1.2.3",
    demandOption: true,
  })
  .strict()
  .parse();

async function main() {
  const { app, version } = parseReleaseTag(releaseTag);
  const ghClient = await GitHubClient.createWithGithubAppTokenFromEnv();

  await deployToProduction(ghClient, appConfig(app), version);
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
