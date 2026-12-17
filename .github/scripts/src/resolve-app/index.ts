import { GitClient, GitHubClient, Utils } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { affectedApps } from "../lib/changes";
import { type App, APPS } from "../lib/consts";

const PR_MESSAGE_KEY = "slash-command-app";

const { app, command, prId, base, runUrl } = await yargs(hideBin(process.argv))
  .option("app", {
    type: "string",
    describe: "App named by the slash command's app= argument; empty infers it from the PR",
    default: "",
  })
  .option("command", {
    type: "string",
    describe: "Slash command being resolved, for example try",
    demandOption: true,
  })
  .option("prId", {
    type: "number",
    describe: "Pull request the command was issued from",
    demandOption: true,
  })
  .option("base", {
    type: "string",
    describe: "Default branch ref the PR is compared against, for example origin/main",
    demandOption: true,
  })
  .option("runUrl", {
    type: "string",
    describe: "Workflow run URL linked from the PR comment",
    demandOption: true,
  })
  .strict()
  .parse();

async function resolveApp(): Promise<App> {
  if (app !== "") {
    const named = APPS.find((candidate) => candidate === app);
    if (named === undefined) {
      throw new Error(`\`app=${app}\` is not an app. Use one of ${APPS.join(", ")}.`);
    }
    return named;
  }

  const changed = await GitClient.create().changedFiles({ base, mergeBase: true });
  const apps = await affectedApps(Utils.required(changed));
  if (apps.length !== 1) {
    throw new Error(
      `This PR affects ${apps.length === 0 ? "no app" : apps.join(", ")}, so \`/${command}\` cannot tell which app it targets. Comment \`/${command} app=<app>\` with one of ${APPS.join(", ")}.`,
    );
  }
  return apps[0]!;
}

async function main() {
  const ghClient = await GitHubClient.createWithGithubAppTokenFromEnv();

  try {
    const resolved = await resolveApp();
    console.log(`/${command} targets ${resolved}.`);
    await ghClient.outputToGithubOutput({ ctx: { app: resolved } });
  } catch (error) {
    await ghClient
      .sendPrMessage({
        prId,
        message: `### \`/${command}\` failed\n\n${error instanceof Error ? error.message : String(error)}\n\nSee the [run](${runUrl}) for details.`,
        key: PR_MESSAGE_KEY,
      })
      .catch((reportError: unknown) => {
        console.error(`Failed to report /${command} failure:`, reportError);
      });

    throw error;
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
