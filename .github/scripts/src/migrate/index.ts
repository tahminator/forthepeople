import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appConfig, appOption } from "../lib/consts";
import { productionDatabaseUrl } from "../lib/env";
import { migrateUp } from "../lib/migrations";

const { app } = await yargs(hideBin(process.argv)).option("app", appOption).strict().parse();

async function main() {
  await migrateUp(appConfig(app), productionDatabaseUrl(app));
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
