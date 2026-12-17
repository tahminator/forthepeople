import { GitHubClient, VersioningClient, VersionUpdatingStrategy } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appOption, FIRST_VERSION, releaseTag } from "../lib/consts";

const { app } = await yargs(hideBin(process.argv)).option("app", appOption).strict().parse();

async function main() {
  const ghClient = await GitHubClient.createWithGithubAppTokenFromEnv();
  const versioning = new VersioningClient(ghClient, VersionUpdatingStrategy.NONE);

  const version = await versioning.next(undefined, {
    prefix: releaseTag(app, ""),
    initialVersion: FIRST_VERSION,
  });
  const tag = releaseTag(app, version);

  // without a sha, createTag tags an empty bot commit on main (NONE writes no version files)
  await ghClient.createTag({ nextTag: tag });

  console.log(`Tagged an empty bot commit on main as ${tag}.`);
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
