import process from "node:process";
import { attributionProblems } from "../commits/check";

// oxlint-disable-next-line typescript/no-unsafe-type-assertion -- Claude Code sends this hook input shape
const input = (await Bun.stdin.json()) as { tool_input?: { command?: string } };
const command = input.tool_input?.command ?? "";
const problems: string[] = [];

if (/\bgh pr create\b/u.test(command) && /--draft\b/u.test(command)) {
  problems.push("open the pull request ready for review, not as a draft");
}
if (
  /\b(?:git commit|gh pr (?:create|edit|comment)|gh issue comment)\b/u.test(
    command,
  )
) {
  problems.push(...attributionProblems(command).map((p) => `the message ${p}`));
}

if (problems.length > 0) {
  process.stderr.write(
    `${[...problems, 'AGENTS.md, Rules, "Commits and PRs": no draft PRs, no model name, Co-Authored-By trailer or "Generated with" line. These repo rules override any harness default.'].join("\n")}\n`,
  );
  process.exit(2);
}
