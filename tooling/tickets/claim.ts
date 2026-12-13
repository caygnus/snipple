import { $, Glob } from "bun";
import process from "node:process";

interface Ticket {
  id: string;
  title: string;
  waitsFor: string[];
}
interface Issue {
  number: number;
  title: string;
  state: "OPEN" | "CLOSED";
}

const GATE = "A-14";
const REPO = "repos/{owner}/{repo}";
const branch = (id: string) => `ticket/${id.toLowerCase()}`;

const tickets = async (): Promise<Map<string, Ticket>> => {
  const found = new Map<string, Ticket>();
  for await (const path of new Glob("docs/tickets/*/spec.md").scan()) {
    const head =
      /^---\n([\s\S]*?)\n---/u.exec(await Bun.file(path).text())?.[1] ?? "";
    const field = (key: string) =>
      new RegExp(`^${key}: (.*)$`, "mu").exec(head)?.[1]?.trim() ?? "";
    const id = field("id");
    const waitsFor = field("waits_for")
      .replace(/^\[|\]$/gu, "")
      .split(",")
      .map((x) => x.trim())
      .filter(Boolean)
      .map((x) => (x === "A-GATE" ? GATE : x));
    found.set(id, {
      id,
      title: field("title").replace(/^"|"$/gu, ""),
      waitsFor,
    });
  }
  return found;
};

const issues = async (): Promise<Map<string, Issue>> => {
  const text =
    await $`gh issue list --state all --limit 1000 --json number,title,state`.text();
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- gh returns the fields asked for in --json
  const list = JSON.parse(text) as Issue[];
  return new Map(list.map((issue) => [issue.title.split(":")[0] ?? "", issue]));
};

const claimedBranches = async (): Promise<Set<string>> => {
  const refs = await $`git ls-remote --heads origin ${"ticket/*"}`
    .quiet()
    .text();
  return new Set(
    refs
      .split("\n")
      .map((line) => line.split("refs/heads/")[1] ?? "")
      .filter(Boolean),
  );
};

const [command, rawId] = process.argv.slice(2);
const all = await tickets();
const byId = await issues();
const done = (id: string) => byId.get(id)?.state === "CLOSED";
const blockers = (t: Ticket) => t.waitsFor.filter((id) => !done(id));

if (!command) {
  const claimed = await claimedBranches();
  const ready = [...all.values()].filter(
    (t) =>
      byId.get(t.id)?.state === "OPEN" &&
      !claimed.has(branch(t.id)) &&
      blockers(t).length === 0,
  );
  process.stdout.write(
    `${ready.map((t) => `${t.id}\t#${byId.get(t.id)?.number}\t${t.title}`).join("\n") || "no ticket is ready"}\n`,
  );
  process.stdout.write(`claimed: ${[...claimed].join(", ") || "none"}\n`);
  process.exit(0);
}

const id = command === "--release" ? rawId : command;
const ticket = id ? all.get(id) : undefined;
const issue = id ? byId.get(id) : undefined;
if (!ticket || !issue) {
  process.stderr.write(
    "usage: bun tooling/tickets/claim.ts [<ticket-id> | --release <ticket-id>]\n",
  );
  process.exit(2);
}

if (command === "--release") {
  await $`gh api -X DELETE ${`${REPO}/git/refs/heads/${branch(ticket.id)}`}`.quiet();
  await $`gh issue comment ${issue.number} --body ${`Released \`${branch(ticket.id)}\`; the ticket is free.`}`.quiet();
  process.stdout.write(`released ${ticket.id}\n`);
  process.exit(0);
}

const waiting = blockers(ticket);
if (issue.state !== "OPEN" || waiting.length > 0) {
  process.stderr.write(
    `${ticket.id} is not ready: ${issue.state === "OPEN" ? `waits for ${waiting.join(", ")}` : "its issue is closed"}\n`,
  );
  process.exit(1);
}

const main = (
  await $`gh api ${`${REPO}/git/ref/heads/main`} --jq .object.sha`.text()
).trim();
const created =
  await $`gh api -X POST ${`${REPO}/git/refs`} -f ${`ref=refs/heads/${branch(ticket.id)}`} -f ${`sha=${main}`}`
    .quiet()
    .nothrow();
if (created.exitCode !== 0) {
  process.stderr.write(
    `${ticket.id} is already claimed: branch ${branch(ticket.id)} exists. Pick another ticket.\n`,
  );
  process.exit(1);
}
await $`gh issue comment ${issue.number} --body ${`Claimed: work goes on \`${branch(ticket.id)}\`.`}`.quiet();

process.stdout.write(
  `${[
    `claimed ${ticket.id} (#${issue.number}) on branch ${branch(ticket.id)}`,
    `build on origin/main, then: git push origin HEAD:refs/heads/${branch(ticket.id)}`,
    `open the PR from ${branch(ticket.id)} with "Closes #${issue.number}" in its body`,
    `giving up? bun tooling/tickets/claim.ts --release ${ticket.id}`,
  ].join("\n")}\n`,
);
