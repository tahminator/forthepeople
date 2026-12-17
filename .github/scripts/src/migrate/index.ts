import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { appConfig, appOption } from "../lib/consts";
import { parseCiEnv } from "../lib/env";
import { migrateUp } from "../lib/migrations";

const { app } = await yargs(hideBin(process.argv)).option("app", appOption).strict().parse();

async function main() {
  const config = appConfig(app);
  const { [config.productionDatabaseUrlEnv]: databaseUrl } = parseCiEnv([
    config.productionDatabaseUrlEnv,
  ]);

  await migrateUp(config, databaseUrl);
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
