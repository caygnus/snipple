import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import process from "node:process";
import { parseArgs } from "node:util";
import { projectId } from "./config";
import {
  DEPLOY_FOLDERS,
  ENVS,
  foldersFor,
  keysFor,
  PLACEHOLDER,
  type Env,
} from "./manifest";

const infisical = async (args: string[]) => {
  const proc = Bun.spawn(["infisical", "--silent", ...args], {
    stdin: "ignore",
    stdout: "pipe",
    stderr: "pipe",
  });
  const [out, err, code] = await Promise.all([
    new Response(proc.stdout).text(),
    new Response(proc.stderr).text(),
    proc.exited,
  ]);
  return { out, err: err.trim().split("\n")[0] ?? "", code };
};

const scope = (env: Env, path: string) => [
  "--env",
  env,
  "--path",
  path,
  ...(projectId ? ["--projectId", projectId] : []),
];

interface Entry {
  name: string;
  value: string;
}

const field = (item: object, name: string): string | undefined => {
  const value: unknown = Reflect.get(item, name);
  return typeof value === "string" ? value : undefined;
};

const parseList = (out: string): Entry[] => {
  const parsed: unknown = JSON.parse(out);
  const list: unknown =
    typeof parsed === "object" && parsed !== null && !Array.isArray(parsed)
      ? Reflect.get(parsed, "folders")
      : parsed;
  return (Array.isArray(list) ? (list as unknown[]) : []).flatMap((item) => {
    if (typeof item !== "object" || item === null) return [];
    const name =
      field(item, "key") ?? field(item, "secretKey") ?? field(item, "name");
    return name
      ? [
          {
            name,
            value: field(item, "value") ?? field(item, "secretValue") ?? "",
          },
        ]
      : [];
  });
};

const readFolder = async (
  env: Env,
  folder: string,
): Promise<{ values: Map<string, string> | null; err: string }> => {
  const { out, err, code } = await infisical([
    "export",
    ...scope(env, `/${folder}`),
    "--format=json",
    "--expand=false",
    "--include-imports=false",
  ]);
  if (code !== 0) return { values: null, err };
  const values = new Map<string, string>();
  for (const entry of parseList(out)) values.set(entry.name, entry.value);
  return { values, err: "" };
};

const readFolders = async (env: Env): Promise<Set<string> | null> => {
  const { out, code } = await infisical([
    "secrets",
    "folders",
    "get",
    ...scope(env, "/"),
    "-o",
    "json",
  ]);
  if (code !== 0) return null;
  return new Set(parseList(out).map((entry) => entry.name));
};

const unset = (value: string | undefined) =>
  value === undefined || value.trim() === "" || value === PLACEHOLDER;

const fail = (message: string): never => {
  process.stderr.write(`${message}\n`);
  return process.exit(1);
};

const { positionals, values: flags } = parseArgs({
  allowPositionals: true,
  options: {
    env: { type: "string" },
    "dry-run": { type: "boolean", default: false },
    scope: { type: "string" },
    from: { type: "string" },
    "default-folder": { type: "string" },
  },
});

const command = positionals[0];
const isEnv = (value: string): value is Env => ENVS.some((e) => e === value);

const envs = (fallback?: Env): Env[] => {
  const given = flags.env ?? fallback;
  if (given === "all") return ENVS;
  if (given && isEnv(given)) return [given];
  return fail(
    `--env must be dev, staging, prod or all (got ${given ?? "nothing"})`,
  );
};

const say = (line: string) => process.stdout.write(`${line}\n`);

const ensureFolder = async (
  env: Env,
  folder: string,
  known: Set<string> | null,
) => {
  if (known?.has(folder)) return;
  const { err, code } = await infisical([
    "secrets",
    "folders",
    "create",
    "-n",
    folder,
    ...scope(env, "/"),
  ]);
  if (code === 0) return;
  if ((await readFolders(env))?.has(folder)) return;
  fail(`[${env}] could not create /${folder}: ${err}`);
};

const init = async () => {
  const dry = flags["dry-run"];
  let created = 0;
  for (const env of envs("prod")) {
    const folders = await readFolders(env);
    if (folders === null)
      say(
        `[${env}] could not read Infisical (not logged in?); listing the full plan`,
      );
    for (const folder of foldersFor(env)) {
      const wanted = keysFor(env).filter((k) => k.folder === folder);
      const { values } = folders?.has(folder)
        ? await readFolder(env, folder)
        : { values: null };
      if (!folders?.has(folder)) {
        say(`[${env}] ${dry ? "would create" : "create"} folder /${folder}`);
        created += 1;
        if (!dry) await ensureFolder(env, folder, folders);
      }
      const missing = wanted.filter((k) => !k.manual && !values?.has(k.name));
      for (const key of missing) {
        say(
          `[${env}] ${dry ? "would create" : "create"} /${folder}/${key.name}`,
        );
        created += 1;
      }
      for (const key of wanted.filter(
        (k) => k.manual && !values?.has(k.name),
      )) {
        say(`[${env}] by hand, not created: /${folder}/${key.name}`);
      }
      if (!dry && missing.length > 0) {
        const { err, code } = await infisical([
          "secrets",
          "set",
          ...scope(env, `/${folder}`),
          ...missing.map((k) => `${k.name}=${PLACEHOLDER}`),
        ]);
        if (code !== 0)
          fail(`[${env}] could not set keys in /${folder}: ${err}`);
      }
    }
  }
  say(`${dry ? "would create" : "created"} ${created} folder(s) and key(s)`);
};

const check = async () => {
  const only = flags.scope === "deploy" ? new Set(DEPLOY_FOLDERS) : null;
  let blocking = 0;
  for (const env of envs("prod")) {
    for (const folder of foldersFor(env)) {
      if (only && !only.has(folder)) continue;
      const { values, err } = await readFolder(env, folder);
      const required: string[] = [];
      const optional: string[] = [];
      for (const key of keysFor(env).filter((k) => k.folder === folder)) {
        if (!unset(values?.get(key.name))) continue;
        (key.optional ? optional : required).push(key.name);
      }
      blocking += required.length;
      if (required.length > 0 || optional.length > 0) {
        say(
          `[${env}] /${folder}${values === null ? ` (unreadable: ${err || "missing folder"})` : ""}`,
        );
        for (const name of required)
          say(`  required, missing or placeholder: ${name}`);
        for (const name of optional) say(`  optional, not set: ${name}`);
      }
    }
  }
  if (blocking > 0)
    fail(`${blocking} required key(s) still missing or ${PLACEHOLDER}`);
  say("secrets: every required key is set.");
};

const parseEnvFile = (text: string): Map<string, string> => {
  const found = new Map<string, string>();
  const lines = text.split(/\r?\n/u);
  for (let i = 0; i < lines.length; i += 1) {
    const match = /^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=(.*)$/u.exec(
      lines[i] ?? "",
    );
    if (!match?.[1]) continue;
    let value = (match[2] ?? "").trim();
    const quote =
      value.startsWith('"') || value.startsWith("'") ? value.slice(0, 1) : "";
    if (quote) {
      while (
        !(value.length > 1 && value.endsWith(quote)) &&
        i + 1 < lines.length
      ) {
        i += 1;
        value += `\n${lines[i] ?? ""}`;
      }
      value = value.slice(1, value.endsWith(quote) ? -1 : undefined);
    } else {
      value = value.replace(/\s+#.*$/u, "");
    }
    found.set(match[1], value);
  }
  return found;
};

const importFile = async () => {
  if (!flags.env || flags.env === "all")
    fail("import needs one --env: dev, staging or prod");
  const env = envs()[0] ?? fail("no environment");
  const file = flags.from ?? fail("--from <file> is required for import");
  const dry = flags["dry-run"];
  const fallback = flags["default-folder"]?.replace(/^\//u, "");
  const known = new Map(keysFor(env).map((k) => [k.name, k.folder]));
  const all = new Set(ENVS.flatMap((e) => keysFor(e).map((k) => k.name)));
  const source = parseEnvFile(await Bun.file(file).text());
  const folders = dry ? null : await readFolders(env);
  const cache = new Map<string, Map<string, string> | null>();
  const dir = await mkdtemp(join(tmpdir(), "snipple-import-"));
  try {
    for (const [name, value] of source) {
      if (!known.has(name) && all.has(name)) {
        say(`skipped (not used in ${env}): ${name}`);
        continue;
      }
      const folder = known.get(name) ?? fallback;
      if (!folder) {
        say(`unknown: ${name}`);
        continue;
      }
      if (unset(value)) {
        say(`skipped (empty or placeholder): ${name}`);
        continue;
      }
      if (!cache.has(folder))
        cache.set(folder, dry ? null : (await readFolder(env, folder)).values);
      if (!unset(cache.get(folder)?.get(name))) {
        say(`skipped (already set): /${folder}/${name}`);
        continue;
      }
      say(`${dry ? "would move" : "moved"}: ${name} -> /${folder}`);
      if (dry) continue;
      await ensureFolder(env, folder, folders);
      const path = join(dir, "value");
      await writeFile(path, value, { mode: 0o600 });
      const { err, code } = await infisical([
        "secrets",
        "set",
        ...scope(env, `/${folder}`),
        `${name}=@${path}`,
      ]);
      if (code !== 0)
        fail(
          `could not set /${folder}/${name}: ${err.replaceAll(value, "***")}`,
        );
    }
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
};

if (command === "init") await init();
else if (command === "check") await check();
else if (command === "import") await importFile();
else
  fail(
    "usage: cli.ts init|check|import --env=dev|staging|prod|all [--dry-run]",
  );
