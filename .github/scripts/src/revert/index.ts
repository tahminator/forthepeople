import { GitHubClient } from "@tahminator/pipeline";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appConfig, appOption } from "../lib/consts";
import { parseCiEnv } from "../lib/env";
import { describeSchemaVersion, migrateDown, readSchemaVersion } from "../lib/migrations";
import {
  deployToProduction,
  readProductionTag,
  readTryState,
  reportToPr,
  type TryState,
} from "../lib/production";
import { completeStatusCheck, startStatusCheck, updateStatusCheck } from "../lib/status-check";

const { app, prId, sha, author, runUrl } = await yargs(hideBin(process.argv))
  .option("app", appOption)
  .option("prId", {
    type: "number",
    describe: "Pull request the command was issued from",
    demandOption: true,
  })
  .option("sha", {
    type: "string",
    describe: "Full SHA of the pull request head; the status check is published on it",
    demandOption: true,
  })
  .option("author", {
    type: "string",
    describe: "Username of the person who triggered the command",
    demandOption: true,
  })
  .option("runUrl", {
    type: "string",
    describe: "Workflow run URL linked from the PR comment",
    demandOption: true,
  })
  .strict()
  .parse();

async function main() {
  const config = appConfig(app);
  const {
    _GITHUB_APP_APP_ID,
    _GITHUB_APP_INSTALLATION_ID,
    _GITHUB_APP_PEM_CONTENT,
    [config.productionDatabaseUrlEnv]: databaseUrl,
  } = parseCiEnv([
    "_GITHUB_APP_APP_ID",
    "_GITHUB_APP_INSTALLATION_ID",
    "_GITHUB_APP_PEM_CONTENT",
    config.productionDatabaseUrlEnv,
  ]);

  const ghClient = await GitHubClient.createWithGithubAppToken({
    appId: _GITHUB_APP_APP_ID,
    installationId: _GITHUB_APP_INSTALLATION_ID,
    privateKey: _GITHUB_APP_PEM_CONTENT,
  });

  let state: TryState | undefined;
  let checkRunId: number | undefined;

  try {
    checkRunId = await startStatusCheck(ghClient, {
      name: `Revert ${app} production`,
      sha,
      detailsUrl: runUrl,
      output: {
        title: "Checking production",
        summary: `Checking that ${app} production still runs this PR's \`/try\` image.`,
      },
    });

    state = await readTryState(ghClient, config, prId);
    if (state === undefined) {
      throw new Error(`This PR has no live \`/try app=${app}\` to revert.`);
    }

    const current = await readProductionTag(config);
    if (current !== state.tried) {
      throw new Error(
        `Production now runs \`${current}\`, not this PR's \`${state.tried}\`, so restoring \`${state.revertTo}\` would overwrite a newer deploy.`,
      );
    }

    const currentSchema = await readSchemaVersion(config, databaseUrl);
    if (currentSchema.dirty) {
      throw new Error(
        `The ${app} production database is dirty at ${describeSchemaVersion(currentSchema)}, so nothing was reverted.`,
      );
    }
    const schemaVersion = currentSchema.version ?? null;
    if (schemaVersion !== state.triedSchemaVersion && schemaVersion !== state.revertSchemaVersion) {
      throw new Error(
        `Production is at ${describeSchemaVersion(currentSchema)}, not this PR's schema ${state.triedSchemaVersion === null ? "with no migrations" : `at version ${state.triedSchemaVersion}`}, so migrations were not rolled back.`,
      );
    }

    await updateStatusCheck(ghClient, checkRunId, {
      title: "Rolling back production database",
      summary: `Rolling back the production database to ${state.revertSchemaVersion === null ? "no migrations" : `version ${state.revertSchemaVersion}`} from ${describeSchemaVersion(currentSchema)}.`,
    });

    if ((currentSchema.version ?? null) !== state.revertSchemaVersion) {
      await migrateDown(config, databaseUrl, state.revertSchemaVersion ?? 0);
      const revertedSchema = await readSchemaVersion(config, databaseUrl);
      if (revertedSchema.dirty || (revertedSchema.version ?? null) !== state.revertSchemaVersion) {
        throw new Error(
          `Rolling back did not reach ${state.revertSchemaVersion === null ? "no migrations" : `version ${state.revertSchemaVersion}`}; nothing was deployed.`,
        );
      }
    }

    await updateStatusCheck(ghClient, checkRunId, {
      title: "Restoring production",
      summary: `Restoring \`${config.dockerImage}:${state.revertTo}\` in production, replacing \`${current}\`.`,
    });

    await deployToProduction(ghClient, config, state.revertTo);

    const summary = `@${author} restored \`${config.dockerImage}:${state.revertTo}\` in production with \`/revert app=${app}\`, replacing \`${current}\`. ([run](${runUrl}))

Database migrations were rolled back to ${state.revertSchemaVersion === null ? "no migrations" : `version ${state.revertSchemaVersion}`} from ${describeSchemaVersion(currentSchema)}.`;

    await reportToPr(ghClient, config, prId, `### ${app} production reverted\n\n${summary}`);
    await completeStatusCheck(ghClient, checkRunId, "success", {
      title: `${app} production reverted`,
      summary,
    });
  } catch (error) {
    const summary = `${error instanceof Error ? error.message : String(error)}

See the [run](${runUrl}) for details.`;

    await reportToPr(
      ghClient,
      config,
      prId,
      `### \`/revert app=${app}\` failed\n\n${summary}`,
      state,
    ).catch((reportError: unknown) => {
      console.error("Failed to report /revert failure:", reportError);
    });
    if (checkRunId !== undefined) {
      await completeStatusCheck(ghClient, checkRunId, "failure", {
        title: `/revert app=${app} failed`,
        summary,
      });
    }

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
