import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appConfig, parseReleaseTag } from "../lib/consts";
import { githubAppToken } from "../lib/env";

const { releaseTag } = await yargs(hideBin(process.argv))
  .option("releaseTag", {
    type: "string",
    describe: "Release tag to build the Mac app for, for example spot/1.2.3",
    demandOption: true,
  })
  .strict()
  .parse();

const NOTES = `Needs a Mac with Apple silicon. Unzip the download and move spot to Applications.

spot is not signed with an Apple Developer ID, so macOS blocks it the first time. Try to open it once, then choose **Open Anyway** in System Settings > Privacy & Security.`;

async function main() {
  const { app, version } = parseReleaseTag(releaseTag);
  const { dir } = appConfig(app);
  const zip = `${dir}/bin/${app}-${version}-mac-arm64.zip`;

  await $`pnpm install --frozen-lockfile --filter ${`{${dir}/js}...`}`;
  await $`just ${app} desktop-build ${version}`;
  await $`ditto -c -k --keepParent ${dir}/bin/${app}.app ${zip}`;

  const token = await githubAppToken();
  await $`gh release create ${releaseTag} ${zip} --verify-tag --title ${`${app} ${version}`} --notes ${NOTES}`.env(
    { ...process.env, GH_TOKEN: token },
  );
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
