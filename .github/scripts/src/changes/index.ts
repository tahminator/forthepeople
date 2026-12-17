import { GitHubClient } from "@tahminator/pipeline";
import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { affectedApps, changedFiles } from "../lib/changes";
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

async function hasCommit(ref: string) {
  const { exitCode } = await $`git cat-file -e ${`${ref}^{commit}`}`.quiet().nothrow();

  return exitCode === 0;
}

async function resolveApps(): Promise<App[]> {
  if (/^0*$/.test(base)) {
    console.log(`No base commit (${base || "empty"}), so every app is affected.`);
    return [...APPS];
  }

  if (!(await hasCommit(base))) {
    await $`git fetch --quiet --depth=1 origin ${base}`.nothrow();
  }
  if (!(await hasCommit(base))) {
    console.log(`Base commit ${base} is unreachable, so every app is affected.`);
    return [...APPS];
  }

  return affectedApps(await changedFiles(base));
}

async function main() {
  const apps = await resolveApps();
  console.log(`Affected apps: ${apps.length > 0 ? apps.join(", ") : "none"}`);

  const ghClient = await GitHubClient.createWithDefaultCiToken();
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
