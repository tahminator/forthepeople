import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";

const apps = ["cal", "eml", "fin", "sklcreds", "spot"];
const missing = apps.filter((app) => !existsSync(`../../apps/${app}/js/src/lib/api/schema.gen.ts`));

if (missing.length > 0) {
  throw new Error(
    `Missing API schema for ${missing.join(", ")}; run \`pnpm --dir apps/<app>/js gen\` for each first.`,
  );
}

execFileSync("tsc", ["-b", ...apps.map((app) => `tsconfig.${app}.json`), "tsconfig.sw.json"], {
  stdio: "inherit",
});
