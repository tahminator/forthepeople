import { GitClient, GitHubClient, Utils } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { affectedApps } from "../lib/changes";
import { type App, APPS } from "../lib/consts";

const { base } = await yargs(hideBin(process.argv))
  .option("base", {
    type: "string",
    describe:
      "Commit the changes are compared against: the merge commit's first parent for pull requests, the previous head for pushes. Empty or all zeros selects every app.",
    demandOption: true,
  })
  .strict()
  .parse();

async function resolveApps(): Promise<App[]> {
  if (/^0*$/.test(base)) {
    console.log(`No base commit (${base || "empty"}), so every app is affected.`);
    return [...APPS];
  }

  const git = GitClient.create();
  if (!(await git.ensureCommit(base))) {
    console.log(`Base commit ${base} is unreachable, so every app is affected.`);
    return [...APPS];
  }

  return affectedApps(Utils.required(await git.changedFiles({ base })));
}

async function main() {
  const apps = await resolveApps();
  console.log(`Affected apps: ${apps.length > 0 ? apps.join(", ") : "none"}`);

  const ghClient = await GitHubClient.createWithGithubAppTokenFromEnv();
  await ghClient.outputToGithubOutput({ ctx: { apps } });
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
