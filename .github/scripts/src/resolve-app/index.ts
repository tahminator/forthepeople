import { GitHubClient } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { affectedApps, changedFiles } from "../lib/changes";
import { type App, APPS, GITHUB_OWNER, GITHUB_REPOSITORY } from "../lib/consts";
import { parseCiEnv } from "../lib/env";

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

  const apps = await affectedApps(await changedFiles(base, { fromMergeBase: true }));
  if (apps.length !== 1) {
    throw new Error(
      `This PR affects ${apps.length === 0 ? "no app" : apps.join(", ")}, so \`/${command}\` cannot tell which app it targets. Comment \`/${command} app=<app>\` with one of ${APPS.join(", ")}.`,
    );
  }
  return apps[0]!;
}

async function main() {
  const { _GITHUB_APP_APP_ID, _GITHUB_APP_INSTALLATION_ID, _GITHUB_APP_PEM_CONTENT } = parseCiEnv([
    "_GITHUB_APP_APP_ID",
    "_GITHUB_APP_INSTALLATION_ID",
    "_GITHUB_APP_PEM_CONTENT",
  ]);

  const ghClient = await GitHubClient.createWithGithubAppToken({
    appId: _GITHUB_APP_APP_ID,
    installationId: _GITHUB_APP_INSTALLATION_ID,
    privateKey: _GITHUB_APP_PEM_CONTENT,
  });

  try {
    const resolved = await resolveApp();
    console.log(`/${command} targets ${resolved}.`);
    await ghClient.outputToGithubOutput({ ctx: { app: resolved } });
  } catch (error) {
    await ghClient
      .sendPrMessage({
        prId,
        owner: GITHUB_OWNER,
        repository: GITHUB_REPOSITORY,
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
