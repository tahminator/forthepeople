import { GitHubClient, VersioningClient, VersionUpdatingStrategy } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appOption, FIRST_VERSION, releaseTag } from "../lib/consts";

const { app, sha } = await yargs(hideBin(process.argv))
  .option("app", appOption)
  .option("sha", {
    type: "string",
    describe: "Full commit SHA to tag; CI built the app's production image from it",
    demandOption: true,
  })
  .strict()
  .parse();

async function main() {
  const ghClient = await GitHubClient.createWithGithubAppTokenFromEnv();
  const versioning = new VersioningClient(ghClient, VersionUpdatingStrategy.NONE);

  const version = await versioning.next(undefined, {
    prefix: releaseTag(app, ""),
    initialVersion: FIRST_VERSION,
  });
  const tag = releaseTag(app, version);

  await ghClient.createTag({ nextTag: tag, sha });

  console.log(`Tagged ${sha} as ${tag}.`);
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
