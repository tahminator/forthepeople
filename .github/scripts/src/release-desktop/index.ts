import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appConfig, parseReleaseTag } from "../lib/consts";
import { githubAppToken } from "../lib/env";

const { releaseTag } = await yargs(hideBin(process.argv))
  .option("releaseTag", {
    type: "string",
    describe: "Release tag to build the desktop apps for, for example spot/1.2.3",
    demandOption: true,
  })
  .strict()
  .parse();

const NOTES = `spot isn't signed by Apple or Microsoft, so both systems warn you the first time you open it.

### Mac (Apple silicon)

1. Unzip the \`mac\` download and move spot to Applications.
2. Open spot. macOS says it can't check the app. Close that message.
3. Go to **System Settings > Privacy & Security**, scroll to Security and click **Open Anyway**.

### Windows (64-bit)

1. Right-click the \`windows\` download, choose **Extract All**, and keep everything in the folder together.
2. Open \`spot.exe\`. If Windows says it protected your PC, click **More info**, then **Run anyway**.

If Smart App Control is on, Windows blocks spot without a way to allow it.`;

async function main() {
  const { app, version } = parseReleaseTag(releaseTag);
  const { dir } = appConfig(app);
  const bin = `${dir}/bin`;
  const mac = `${app}-${version}-mac-arm64.zip`;
  const windows = `${app}-${version}-windows-x64.zip`;

  await $`pnpm install --frozen-lockfile --filter ${`{${dir}/js}...`}`;

  await $`just ${app} desktop-build ${version}`;
  await $`ditto -c -k --keepParent ${app}.app ${mac}`.cwd(bin);

  await $`just ${app} desktop-build-windows ${version}`;
  await $`zip -qr ../${windows} ${app}`.cwd(`${bin}/windows`);

  const token = await githubAppToken();
  await $`gh release create ${releaseTag} ${mac} ${windows} --verify-tag --title ${`${app} ${version}`} --notes ${NOTES}`
    .cwd(bin)
    .env({ ...process.env, GH_TOKEN: token });
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
