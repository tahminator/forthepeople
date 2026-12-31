import { createPublicKey } from "node:crypto";

import { Utils } from "@tahminator/pipeline";
import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { changelog } from "../lib/changelog";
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

Unzip the \`windows\` download and open \`spot.exe\`. There is nothing to install, so keep it wherever you like. If Windows says it protected your PC, click **More info**, then **Run anyway**.

If Smart App Control is on, Windows blocks spot without a way to allow it.

### Updating

In spot, open **Settings** and click **Check for updates**.`;

function publicKeyOf(privateKey: string): string {
  const { x } = createPublicKey(privateKey).export({ format: "jwk" });

  return x!;
}

async function main() {
  const { SPOT_UPDATE_KEY: updateKey } = Utils.requiredEnv(["SPOT_UPDATE_KEY"]);
  const buildEnv = { ...process.env, SPOT_UPDATE_PUBLIC_KEY: publicKeyOf(updateKey) };
  const { app, version } = parseReleaseTag(releaseTag);
  const { dir } = appConfig(app);
  const bin = `${dir}/bin`;
  const mac = `${app}-mac-arm64.zip`;
  const windows = `${app}-windows-x64.zip`;
  const manifest = `${app}-update.json`;

  await $`pnpm install --frozen-lockfile --filter ${`{${dir}/js}...`}`;

  await $`just ${app} desktop-build ${version}`.env(buildEnv);
  await $`ditto -c -k --keepParent ${app}.app ${mac}`.cwd(bin);

  await $`just ${app} desktop-build-windows ${version}`.env(buildEnv);
  await $`zip -q ${windows} ${app}.exe`.cwd(bin);

  const wails = (
    await $`go list -m -f ${"{{.Version}}"} github.com/wailsapp/wails/v3`.text()
  ).trim();
  const keyFile = `${process.env.RUNNER_TEMP}/spot-update.key`;
  await Bun.write(keyFile, updateKey, { mode: 0o600 });

  const downloads = `https://github.com/${process.env.GITHUB_REPOSITORY}/releases/download/${releaseTag}`;
  await $`go run github.com/wailsapp/wails/v3/cmd/wails3@${wails} updater manifest -version ${version} -key ${keyFile} -url-prefix ${downloads} -output ${manifest} ${mac} ${windows}`.cwd(
    bin,
  );

  const notes = `${NOTES}\n\n### Changelog\n\n${await changelog(releaseTag)}`;
  const token = await githubAppToken();
  await $`gh release create ${releaseTag} ${mac} ${windows} ${manifest} --verify-tag --title ${`${app} ${version}`} --notes ${notes}`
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
