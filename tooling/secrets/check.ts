import { $ } from "bun";
import process from "node:process";
import { DEPLOY_FOLDERS, KEYS, PLACEHOLDER } from "./manifest";

const SKIP =
  /(^|\/)(bun\.lock|go\.sum)$|\.(png|jpe?g|webp|gif|ico|woff2?|webm|mp4|pdf)$/u;
const ENV_FILE = /(^|\/)\.env(\.[^/]*)?$/u;
const ENV_ALLOWED = /\.(example|sample|template)$/u;
const ALLOW_LINE = /lint:secret-ok\s+\S/u;
const PLACEHOLDER_VALUE =
  /^(|changeme|change-me|placeholder|example|xxx+|\*+|<[^>]*>|\$\{?[A-Z_]+\}?|\$\(.*\))$/iu;

const PATTERNS: [string, RegExp][] = [
  ["private key", /-----BEGIN [A-Z ]*PRIVATE KEY-----/u],
  [
    "github token",
    /\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{50,})\b/u,
  ],
  ["anthropic or openai key", /\bsk-(?:ant-)?[A-Za-z0-9_-]{32,}\b/u],
  ["aws access key", /\b(?:AKIA|ASIA)[0-9A-Z]{16}\b/u],
  ["slack token", /\bxox[abprs]-[A-Za-z0-9-]{10,}\b/u],
  ["google api key", /\bAIza[0-9A-Za-z_-]{35}\b/u],
  ["supabase secret key", /\bsb_secret_[A-Za-z0-9_-]{20,}\b/u],
  [
    "jwt",
    /\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b/u,
  ],
  [
    "password in url",
    /:\/\/[^\s:/@]+:(?!changeme@|postgres@|password@)[^\s:/@$<{]{6,}@(?!localhost|127\.0\.0\.1|host\.docker\.internal)/u,
  ],
];

const WORKFLOW = /^\.github\/(?:workflows|actions)\/.+\.ya?ml$/u;
const WORKFLOW_SECRET_ALLOWED = new Set(["GITHUB_TOKEN"]);
const WORKFLOW_SECRETS =
  /\bsecrets\.(\w+)|\bsecrets\[|\bsecrets:\s*inherit\b|\(secrets\)|\{\{\s*secrets\s*\}\}/gu;

const ENV_ASSIGNMENT =
  /^\s*(?:export\s+)?([A-Z][A-Z0-9_]*(?:KEY|TOKEN|SECRET|PASSWORD|JSON))\s*=\s*(.*)$/u;

const workflowSecretFailures = (
  file: string,
  index: number,
  line: string,
): string[] =>
  [...line.matchAll(WORKFLOW_SECRETS)]
    .filter(([, name]) => !name || !WORKFLOW_SECRET_ALLOWED.has(name))
    .map(
      ([, name]) =>
        `${file}:${index + 1}: reads ${name ? `secrets.${name}` : "secrets"} from GitHub; read it from Infisical through OIDC (docs/secrets.md)`,
    );

const files = (await $`git ls-files -co --exclude-standard`.text())
  .split("\n")
  .filter(Boolean);
const failures: string[] = [];

for (const file of files) {
  if (SKIP.test(file)) continue;

  if (ENV_FILE.test(file) && !ENV_ALLOWED.test(file)) {
    failures.push(
      `${file}: an env file with real values must not be tracked; commit a .env.example`,
    );
    continue;
  }

  const source = await Bun.file(file)
    .text()
    .catch(() => "");

  for (const [index, line] of source.split("\n").entries()) {
    if (ALLOW_LINE.test(line)) continue;

    for (const [name, pattern] of PATTERNS) {
      if (pattern.test(line)) failures.push(`${file}:${index + 1}: ${name}`);
    }

    if (WORKFLOW.test(file)) {
      failures.push(...workflowSecretFailures(file, index, line));
    }

    const assigned = ENV_ASSIGNMENT.exec(line.replace(/\s+#.*$/u, ""));
    const value = assigned?.[2]?.trim().replace(/^["']|["']$/gu, "") ?? "";

    if (assigned && !PLACEHOLDER_VALUE.test(value) && value !== PLACEHOLDER) {
      failures.push(
        `${file}:${index + 1}: ${assigned[1]} has a value; keep real values out of git`,
      );
    }
  }
}

const documented = await Bun.file("docs/secrets.md").text();
const exampleSecrets = (await Bun.file("deploy/.env.example").text()).matchAll(
  /^#?\s*([A-Z][A-Z0-9_]*)=.*#secret\s*$/gmu,
);

for (const [, name] of exampleSecrets) {
  if (name && !documented.includes(`\`${name}\``)) {
    failures.push(
      `deploy/.env.example: ${name} is a secret missing from docs/secrets.md`,
    );
  }
}

const names = new Set(KEYS.map((key) => key.name));
const section = (heading: string) =>
  documented.split(/^## /mu).find((part) => part.startsWith(heading)) ?? "";
const tableNames = (heading: string) =>
  [
    ...section(heading).matchAll(
      /^\|\s*((?:`[A-Z][A-Z0-9_]*`(?:,\s*)?)+)\s*\|/gmu,
    ),
  ].flatMap(([, cell]) => cell?.match(/[A-Z][A-Z0-9_]*/gu) ?? []);

for (const key of KEYS) {
  if (!documented.includes(`\`${key.name}\``)) {
    failures.push(
      `tooling/secrets/manifest.ts: ${key.name} is not in docs/secrets.md`,
    );
  }
}
for (const heading of [
  "Server",
  "Deploy and CI",
  "Android release",
  "Store submissions",
]) {
  for (const name of tableNames(heading)) {
    if (!names.has(name)) {
      failures.push(
        `docs/secrets.md: ${name} (${heading}) is not in tooling/secrets/manifest.ts`,
      );
    }
  }
}

const layout = new Set(
  [...section("Layout").matchAll(/^\|\s*`\/([a-z]+)`/gmu)].map(
    ([, name]) => name,
  ),
);
for (const folder of new Set(KEYS.map((key) => key.folder))) {
  if (!layout.has(folder)) {
    failures.push(
      `docs/secrets.md: folder /${folder} of the manifest is not in the Layout table`,
    );
  }
}
for (const folder of layout) {
  if (!KEYS.some((key) => key.folder === folder)) {
    failures.push(
      `tooling/secrets/manifest.ts: Layout folder /${folder} has no key`,
    );
  }
}

const exampleNames = (await Bun.file("deploy/.env.example").text()).matchAll(
  /^#?\s*([A-Z][A-Z0-9_]*)=.*#secret\s*$/gmu,
);
for (const [, name] of exampleNames) {
  if (name && !names.has(name)) {
    failures.push(
      `deploy/.env.example: ${name} is a secret missing from tooling/secrets/manifest.ts`,
    );
  }
}

const deployYml = await Bun.file("config/deploy.yml").text();
for (const [, name] of deployYml.matchAll(/^\s+- ([A-Z][A-Z0-9_]*)\s*$/gmu)) {
  if (name && !names.has(name)) {
    failures.push(
      `config/deploy.yml: ${name} is not in tooling/secrets/manifest.ts`,
    );
  }
}

const kamalSecrets = await Bun.file(".kamal/secrets").text();
for (const [, name] of deployYml.matchAll(/^\s+- ([A-Z][A-Z0-9_]*)\s*$/gmu)) {
  if (name && !kamalSecrets.includes(`\n${name}=$${name}\n`)) {
    failures.push(`.kamal/secrets: ${name} of config/deploy.yml is missing`);
  }
}

const kamalScript =
  /"kamal": "(.+)"/u.exec(await Bun.file("package.json").text())?.[1] ?? "";
const kamalFolders = [...kamalScript.matchAll(/--path=\/(\w+)/gu)].map(
  ([, folder]) => folder,
);
if (kamalFolders.join(" ") !== DEPLOY_FOLDERS.join(" ")) {
  failures.push(
    "package.json: the kamal script's folders differ from DEPLOY_FOLDERS in tooling/secrets/manifest.ts",
  );
}

const seen = new Set<string>();
for (const { name } of KEYS) {
  if (seen.has(name))
    failures.push(`tooling/secrets/manifest.ts: ${name} is listed twice`);
  seen.add(name);
}

if (failures.length > 0) {
  process.stderr.write(
    `${[
      ...failures,
      "Secrets stay out of git: use a placeholder (changeme) in .env.example and Infisical or deploy/.env for real values.",
      "A workflow reads secrets only from Infisical (GitHub OIDC) or GITHUB_TOKEN; a new secret needs a row in docs/secrets.md.",
      "A reviewed false positive takes `lint:secret-ok <reason>` on the same line.",
    ].join("\n")}\n`,
  );
  process.exit(1);
}

process.stdout.write("secrets: none found.\n");
