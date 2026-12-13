import { $ } from "bun";
import process from "node:process";
import { pullRequest } from "./config";

const TYPES = "feat|fix|docs|refactor|test|perf|build|ci|chore|revert";
const SCOPES =
  "server|fetcher|android|web|extension|telegram|mcp|db|deploy|bench|brand|plans";
const SUBJECT = new RegExp(
  `^(?:${TYPES})(?:\\((?:${SCOPES})\\))?(!)?: (\\S.*)$`,
  "u",
);

const ATTRIBUTION: [string, RegExp][] = [
  ["a Co-Authored-By trailer", /^co-authored-by:/imu],
  ['a "Generated with" line', /^\W*generated with\b/imu],
  ["an assistant's noreply address", /noreply@(?:anthropic|openai)\.com/iu],
  [
    "a model name",
    /\b(?:opus|sonnet|haiku|fable|gpt|gemini)[ -]?\d+(?:\.\d+)?\b/iu,
  ],
];

export const attributionProblems = (text: string): string[] =>
  ATTRIBUTION.filter(([, pattern]) => pattern.test(text)).map(
    ([name]) => `carries ${name}`,
  );

export const commitProblems = (message: string): string[] => {
  const [subject = "", ...rest] = message.split("\n");
  const body = rest.join("\n");
  const match = SUBJECT.exec(subject);
  const problems = attributionProblems(message);

  if (!match) {
    problems.push(
      `subject is not \`type(scope): summary\` with a type from ${TYPES} and a scope from ${SCOPES}`,
    );
    return problems;
  }
  const [, bang, summary = ""] = match;
  if (/^[A-Z]/u.test(summary)) problems.push("summary starts with a capital");
  if (summary.endsWith(".")) problems.push("summary ends with a period");
  if (bang && !/^BREAKING CHANGE: /mu.test(body)) {
    problems.push("`!` needs a `BREAKING CHANGE:` footer");
  }
  return problems;
};

if (import.meta.main) {
  const base = process.argv[2] ?? "origin/main";
  const failures: string[] = [];

  const known = await $`git rev-parse --verify --quiet ${base}`
    .quiet()
    .nothrow();
  const log =
    known.exitCode === 0
      ? await $`git log --no-merges --format=%H%x00%B%x01 ${base}..HEAD`.text()
      : "";
  if (known.exitCode !== 0) {
    process.stdout.write(`commits: ${base} not found, commits skipped.\n`);
  }
  for (const entry of log.split("\u0001")) {
    const [sha = "", message = ""] = entry.trim().split("\u0000");
    if (!sha) continue;
    for (const problem of commitProblems(message.trim())) {
      failures.push(`${sha.slice(0, 7)} ${message.split("\n")[0]}: ${problem}`);
    }
  }

  for (const problem of attributionProblems(pullRequest.body)) {
    failures.push(`pull request body ${problem}`);
  }
  if (pullRequest.draft) {
    failures.push("pull request is a draft; open it ready for review");
  }

  if (failures.length > 0) {
    process.stderr.write(
      `${[...failures, 'See AGENTS.md, Rules, "Commits and PRs". Reword the commits (git commit --amend, or git rebase with exec/reword) and force-push with --force-with-lease; edit the PR body or mark it ready.'].join("\n")}\n`,
    );
    process.exit(1);
  }
  process.stdout.write("commits: ok.\n");
}
