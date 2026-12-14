import { readFileSync } from "node:fs";
import { join } from "node:path";

export const load = (
  platform: string,
  name: "post" | "feed" | "stale",
  at?: string,
) => {
  const html = readFileSync(
    join(import.meta.dirname, "fixtures", platform, `${name}.html`),
    "utf8",
  );
  const url = at ?? /^<!-- url: (\S+) -->/.exec(html)?.[1];
  if (!url) throw new Error(`${platform}/${name}.html has no url comment`);
  return {
    doc: new DOMParser().parseFromString(html, "text/html"),
    loc: new URL(url),
  };
};
