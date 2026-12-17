import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appConfig, appOption } from "../../lib/consts";

const { app } = await yargs(hideBin(process.argv)).option("app", appOption).strict().parse();

async function main() {
  const { dir } = appConfig(app);

  await $`pnpm install --frozen-lockfile --filter ${`{${dir}/js}...`}`;
  await $`just lint-js ${app}`;
  await $`pnpm --dir ${dir}/js build`;
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
