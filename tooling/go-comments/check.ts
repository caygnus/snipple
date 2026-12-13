import process from "node:process";

import { Glob } from "bun";

const MAX_LINES = 2;

const BYPASS = /^\/\/lint:long-comment\s+\S/u;

const UNCOUNTED = /^\/\/(?:[a-z]+:\S|$)/u;

const GENERATED = /^\/\/ Code generated .* DO NOT EDIT\.$/mu;

interface Run {
  start: number;
  lines: number;
  bypassed: boolean;
}

const closingQuote = (line: string, open: string | undefined) => {
  let quote = open;

  for (let index = 0; index < line.length; index += 1) {
    const char = line[index];

    if (quote === undefined && line.startsWith("//", index)) return quote;

    if (quote === undefined && "\"'`".includes(char ?? "")) quote = char;
    else if (char === "\\" && quote !== "`") index += 1;
    else if (char === quote) quote = undefined;
  }

  return quote === "`" ? quote : undefined;
};

const commentRuns = (source: string): Run[] => {
  const runs: Run[] = [];
  let raw: string | undefined;
  let run: Run | undefined;

  for (const [index, line] of source.split("\n").entries()) {
    const text = line.trim();

    if (raw === undefined && text.startsWith("//")) {
      run ??= { start: index + 1, lines: 0, bypassed: false };
      run.bypassed ||= BYPASS.test(text);
      run.lines += UNCOUNTED.test(text) ? 0 : 1;
      continue;
    }

    if (run !== undefined) runs.push(run);

    run = undefined;
    raw = closingQuote(line, raw);
  }

  if (run !== undefined) runs.push(run);

  return runs;
};

const failures: string[] = [];

for await (const file of new Glob("**/*.go").scan(".")) {
  const source = await Bun.file(file).text();

  if (GENERATED.test(source)) continue;

  for (const { start, lines, bypassed } of commentRuns(source)) {
    if (lines > MAX_LINES && !bypassed)
      failures.push(`${file}:${start}: comment is ${lines} lines`);
  }
}

if (failures.length > 0) {
  console.error(
    [
      ...failures,
      `A Go comment has at most ${MAX_LINES} lines. Cut it to the contract or the why.`,
      "Only when a longer one is extremely important, add //lint:long-comment <reason> inside it.",
    ].join("\n"),
  );
  process.exit(1);
}

console.log(`Go comments: none over ${MAX_LINES} lines.`);
