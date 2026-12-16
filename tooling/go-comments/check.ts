import process from "node:process";

import { $, Glob } from "bun";

const DIRECTIVE = /^\/\/(?:nolint|go:|lint:|line )/u;

const NOLINT = /^\/\/nolint:(?<names>[\w,-]+)/u;

const GENERATED = /^\/\/ Code generated .* DO NOT EDIT\.$/mu;

const commentStart = (line: string, open: string | undefined) => {
  let quote = open;

  for (let index = 0; index < line.length; index += 1) {
    const char = line[index];

    if (quote === undefined && line.startsWith("//", index))
      return { at: index, quote };
    if (quote === undefined && line.startsWith("/*", index))
      return { at: index, quote };

    if (quote === undefined && "\"'`".includes(char ?? "")) quote = char;
    else if (char === "\\" && quote !== "`") index += 1;
    else if (char === quote) quote = undefined;
  }

  return { at: -1, quote: quote === "`" ? quote : undefined };
};

const linters = await $`golangci-lint linters`.quiet().text();

const enabled = new Set(
  linters.split("\nDisabled by")[0]?.match(/^[a-z0-9]+(?=:)/gmu),
);

const failures: string[] = [];

for await (const file of new Glob("**/*.go").scan(".")) {
  const source = await Bun.file(file).text();

  if (GENERATED.test(source)) continue;

  let quote: string | undefined;

  for (const [index, line] of source.split("\n").entries()) {
    const found = commentStart(line, quote);

    quote = found.quote;

    if (found.at < 0) continue;

    const comment = line.slice(found.at);

    if (!DIRECTIVE.test(comment))
      failures.push(`${file}:${index + 1}: comment`);

    const names = NOLINT.exec(comment)?.groups?.["names"]?.split(",") ?? [];

    for (const name of names)
      if (!enabled.has(name))
        failures.push(
          `${file}:${index + 1}: nolint for ${name}, which is off in .golangci.yaml`,
        );
  }
}

if (failures.length > 0) {
  console.error(
    [
      ...failures,
      "Go files carry no comments: name things so the code reads, and put a why in the commit or docs/.",
      "Only directives stay: //nolint:<linter> // <reason>, //go:..., //lint:...",
      "A nolint for a linter that is off does nothing: delete it.",
    ].join("\n"),
  );
  process.exit(1);
}

console.log("Go files: no comments, no nolint for a linter that is off.");
