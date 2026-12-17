import { createAppAuth } from "@octokit/auth-app";
import { Octokit } from "@octokit/rest";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import {
  appOption,
  FIRST_VERSION,
  GITHUB_OWNER,
  GITHUB_REPOSITORY,
  releaseTag,
} from "../lib/consts";
import { parseCiEnv } from "../lib/env";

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
  const { _GITHUB_APP_APP_ID, _GITHUB_APP_INSTALLATION_ID, _GITHUB_APP_PEM_CONTENT } = parseCiEnv([
    "_GITHUB_APP_APP_ID",
    "_GITHUB_APP_INSTALLATION_ID",
    "_GITHUB_APP_PEM_CONTENT",
  ]);

  // a GitHub App token, unlike the default CI token, lets the tag push trigger CD
  const octokit = new Octokit({
    authStrategy: createAppAuth,
    auth: {
      appId: _GITHUB_APP_APP_ID,
      installationId: _GITHUB_APP_INSTALLATION_ID,
      privateKey: _GITHUB_APP_PEM_CONTENT,
    },
  });

  const prefix = `tags/${releaseTag(app, "")}`;
  const refs = await octokit.paginate(octokit.rest.git.listMatchingRefs, {
    owner: GITHUB_OWNER,
    repo: GITHUB_REPOSITORY,
    ref: prefix,
  });

  const latest = refs
    .map(({ ref }) => ref.slice(`refs/${prefix}`.length))
    .filter((version) => /^\d+\.\d+\.\d+$/.test(version))
    .reduce<string | undefined>(
      (newest, version) =>
        newest === undefined || Bun.semver.order(version, newest) > 0 ? version : newest,
      undefined,
    );

  const [major, minor, patch] = latest?.split(".").map(Number) ?? [];
  const tag = releaseTag(
    app,
    latest === undefined ? FIRST_VERSION : `${major}.${minor}.${patch! + 1}`,
  );

  await octokit.rest.git.createRef({
    owner: GITHUB_OWNER,
    repo: GITHUB_REPOSITORY,
    ref: `refs/tags/${tag}`,
    sha,
  });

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
