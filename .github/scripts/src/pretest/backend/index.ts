import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appOption } from "../../lib/consts";

const { app } = await yargs(hideBin(process.argv)).option("app", appOption).strict().parse();

async function main() {
  await $`just lint-go ${app}`;
  await $`just fmt-check-go ${app}`;
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
