import path from "node:path";

import { $ } from "bun";

import { type App, APPS, appConfig } from "./consts";

type Owners = Map<string, Set<App>>;

type PackageManifest = {
  name?: string;
  dependencies?: Record<string, string>;
  devDependencies?: Record<string, string>;
  peerDependencies?: Record<string, string>;
  optionalDependencies?: Record<string, string>;
};

/** `fromMergeBase` compares HEAD against its merge base with `base`, like `base...HEAD`. */
export async function changedFiles(base: string, { fromMergeBase = false } = {}) {
  const flags = fromMergeBase ? ["--merge-base"] : [];
  const output = await $`git diff --name-only --no-renames ${flags} ${base} HEAD`.text();

  return output.split("\n").filter((file) => file.length > 0);
}

/**
 * A path affects the apps that own it: the app whose `apps/<app>/` holds it, the apps whose Go
 * dependencies (tests included) contain its nearest Go package, and the apps whose JS workspace
 * dependency closure contains its nearest workspace package. A path no app owns, such as `.github/`,
 * `go.mod`, the root Justfile, `tools/` or a shared package no app uses, affects every app so it
 * still gets checked. Markdown anywhere and agent skills under `.agents/` affect none, since no
 * image ships them.
 */
export async function affectedApps(paths: string[]): Promise<App[]> {
  const relevant = paths.filter((file) => !file.endsWith(".md") && !file.startsWith(".agents/"));
  if (relevant.length === 0) {
    return [];
  }

  const root = (await $`git rev-parse --show-toplevel`.text()).trim();
  const [goOwners, jsOwners] = await Promise.all([goPackageOwners(root), jsPackageOwners(root)]);

  const affected = new Set<App>();
  for (const file of relevant) {
    const owners = new Set([
      ...APPS.filter((app) => file.startsWith(`${appConfig(app).dir}/`)),
      ...nearestOwners(goOwners, file),
      ...nearestOwners(jsOwners, file),
    ]);
    if (owners.size === 0) {
      return [...APPS];
    }
    for (const app of owners) {
      affected.add(app);
    }
  }

  return APPS.filter((app) => affected.has(app));
}

function nearestOwners(owners: Owners, file: string): Set<App> {
  for (let dir = path.posix.dirname(file); ; dir = path.posix.dirname(dir)) {
    const found = owners.get(dir);
    if (found !== undefined) {
      return found;
    }
    if (dir === ".") {
      return new Set();
    }
  }
}

async function goPackageDirs(root: string, flags: string[], pattern: string) {
  const output = await $`go list ${flags} -f ${"{{.Dir}}"} ${pattern}`.cwd(root).text();

  return output
    .split("\n")
    .filter((dir) => dir.length > 0)
    .map((dir) => path.relative(root, dir) || ".")
    .filter((dir) => !dir.startsWith("..") && !path.isAbsolute(dir));
}

/** Every Go package in the module, mapped to the apps that depend on it. */
async function goPackageOwners(root: string): Promise<Owners> {
  const [all, ...deps] = await Promise.all([
    goPackageDirs(root, [], "./..."),
    ...APPS.map((app) => goPackageDirs(root, ["-deps", "-test"], `./${appConfig(app).dir}/...`)),
  ]);

  const owners: Owners = new Map(all.map((dir) => [dir, new Set()]));
  APPS.forEach((app, i) => {
    for (const dir of deps[i]!) {
      owners.get(dir)?.add(app);
    }
  });

  return owners;
}

/** Every pnpm workspace package, mapped to the apps whose JS package depends on it transitively. */
async function jsPackageOwners(root: string): Promise<Owners> {
  const workspace = Bun.YAML.parse(await Bun.file(`${root}/pnpm-workspace.yaml`).text()) as {
    packages: string[];
  };

  const packages = new Map<string, { dir: string; manifest: PackageManifest }>();
  for (const pattern of workspace.packages) {
    for await (const file of new Bun.Glob(`${pattern}/package.json`).scan({ cwd: root })) {
      const manifest = (await Bun.file(`${root}/${file}`).json()) as PackageManifest;
      if (manifest.name !== undefined) {
        packages.set(manifest.name, { dir: path.posix.dirname(file), manifest });
      }
    }
  }

  const owners: Owners = new Map([...packages.values()].map(({ dir }) => [dir, new Set()]));
  for (const app of APPS) {
    const pending = [...packages.values()].filter(({ dir }) => dir === `${appConfig(app).dir}/js`);
    for (let next = pending.pop(); next !== undefined; next = pending.pop()) {
      const appOwners = owners.get(next.dir)!;
      if (appOwners.has(app)) {
        continue;
      }
      appOwners.add(app);

      const { dependencies, devDependencies, peerDependencies, optionalDependencies } =
        next.manifest;
      for (const name of Object.keys({
        ...dependencies,
        ...devDependencies,
        ...peerDependencies,
        ...optionalDependencies,
      })) {
        const dependency = packages.get(name);
        if (dependency !== undefined) {
          pending.push(dependency);
        }
      }
    }
  }

  return owners;
}
