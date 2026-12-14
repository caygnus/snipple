import { readFileSync } from "node:fs";
import { join } from "node:path";

export const load = (platform: string, name: string, at?: string) => {
  const html = readFileSync(
    join("src/extract/fixtures", platform, `${name}.html`),
    "utf8",
  );
  const url = at ?? /^<!-- url: (\S+) -->/.exec(html)?.[1] ?? "";
  return {
    doc: new DOMParser().parseFromString(html, "text/html"),
    loc: new URL(url),
  };
};
