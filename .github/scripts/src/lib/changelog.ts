import { GitClient, Utils } from "@tahminator/pipeline";
import { $ } from "bun";

import { affectedApps } from "./changes";
import { parseReleaseTag, releaseTag } from "./consts";

/**
 * A Markdown list of the commits between the app's previous release and `tag` that affect the app,
 * newest first. CI's empty version commits change no files, so they never show up.
 */
export async function changelog(tag: string): Promise<string> {
  const { app } = parseReleaseTag(tag);
  const tags = await $`git tag --list ${releaseTag(app, "*")} --sort=-version:refname`.text();
  const versions = tags.trim().split("\n");
  const previous = versions[versions.indexOf(tag) + 1];
  const range = previous === undefined ? tag : `${previous}..${tag}`;

  const git = GitClient.create();
  const entries: string[] = [];
  for await (const line of $`git log --format=${"%H %s"} ${range}`.lines()) {
    const [sha, ...subject] = line.split(" ");
    if (!sha) {
      continue;
    }

    const files = Utils.required(await git.changedFiles({ base: `${sha}^`, head: sha }));
    if ((await affectedApps(files)).includes(app)) {
      entries.push(`- ${subject.join(" ")}`);
    }
  }

  return entries.join("\n");
}
