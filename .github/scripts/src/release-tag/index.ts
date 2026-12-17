import { GitHubClient } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { parseReleaseTag } from "../lib/consts";

const { releaseTag } = await yargs(hideBin(process.argv))
  .option("releaseTag", {
    type: "string",
    describe: "Release tag to split into its app and version, for example eml-1.2.3",
    demandOption: true,
  })
  .strict()
  .parse();

async function main() {
  const { app, version } = parseReleaseTag(releaseTag);
  console.log(`${releaseTag} releases ${app} ${version}.`);

  const ghClient = await GitHubClient.createWithGithubAppTokenFromEnv();
  await ghClient.outputToGithubOutput({ ctx: { app, version } });
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
