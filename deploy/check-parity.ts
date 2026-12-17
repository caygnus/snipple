import process from "node:process";

import { readFileSync } from "node:fs";

interface Env {
  clear?: Record<string, unknown>;
  secret?: string[];
}
interface Deploy {
  image: string;
  registry: { server: string };
  accessories: Record<string, { image: string; env?: Env }>;
  env: Env;
}
interface Service {
  image?: string;
  environment?: string[] | Record<string, string | null>;
}

const root = new URL("..", import.meta.url).pathname;
const read = (path: string) => readFileSync(root + path, "utf8");

// oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the YAML shape is what this script checks
const kamal = Bun.YAML.parse(read("config/deploy.yml")) as Deploy;
// oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the YAML shape is what this script checks
const compose = Bun.YAML.parse(read("deploy/compose.yaml")) as {
  services: Record<string, Service>;
};

const examples = [
  ...read("deploy/.env.example").matchAll(
    /^(?:# )?(SNIPPLE_[A-Z0-9_]+)=.*?( #secret)?$/gm,
  ),
];
const exampleNames = new Set(examples.map((m) => m[1] ?? ""));
const exampleSecrets = new Set(
  examples.filter((m) => m[2]).map((m) => m[1] ?? ""),
);

const names = (list: string[] = []) =>
  list
    .map((e) => e.split("=", 1)[0] ?? "")
    .filter((n) => n.startsWith("SNIPPLE_"));
const passedThrough = (env: Service["environment"] = []) =>
  names(
    Array.isArray(env)
      ? env
      : Object.keys(env).filter((name) => env[name] === null),
  );
const kamalEnvs = [
  kamal.env,
  ...Object.values(kamal.accessories).map((a) => a.env),
];
const kamalNames = kamalEnvs.flatMap((e) =>
  names([...Object.keys(e?.clear ?? {}), ...(e?.secret ?? [])]),
);
const composeNames = Object.values(compose.services).flatMap((s) =>
  passedThrough(s.environment),
);
const migrateOnly = new Set(
  passedThrough(compose.services.migrate?.environment),
);

const errors: string[] = [];
const check = (ok: boolean, msg: string) => ok || errors.push(msg);

const kamalImages = new Set([
  `${kamal.registry.server}/${kamal.image}`,

  ...Object.values(kamal.accessories).map((a) => a.image.replace(/:.*/, "")),
]);
const composeImages = new Set(
  Object.values(compose.services).flatMap((s) =>
    s.image?.startsWith("ghcr.io/") ? [s.image] : [],
  ),
);
for (const image of kamalImages)
  check(
    composeImages.has(image),
    `image ${image} is in config/deploy.yml but not deploy/compose.yaml`,
  );
for (const image of composeImages)
  check(
    kamalImages.has(image),
    `image ${image} is in deploy/compose.yaml but not config/deploy.yml`,
  );

for (const n of kamalNames)
  check(
    exampleNames.has(n),
    `${n} is in config/deploy.yml but not deploy/.env.example`,
  );
for (const n of composeNames)
  check(
    exampleNames.has(n),
    `${n} is in deploy/compose.yaml but not deploy/.env.example`,
  );

const hostedSecrets = new Set(kamal.env.secret);
for (const n of exampleSecrets) {
  if (!migrateOnly.has(n))
    check(
      hostedSecrets.has(n),
      `${n} is a secret in deploy/.env.example but not in config/deploy.yml`,
    );
}
const required = read("deploy/.env.example").matchAll(
  /^(SNIPPLE_[A-Z0-9_]+)=/gm,
);
for (const [, n = ""] of required)
  check(
    migrateOnly.has(n) || kamalNames.includes(n),
    `${n} is required in deploy/.env.example but not in config/deploy.yml`,
  );
for (const n of migrateOnly)
  check(
    !hostedSecrets.has(n),
    `${n} is migrate-only and must not be in config/deploy.yml env.secret`,
  );

const fetcher = compose.services.fetcher;
const egress = compose.services["egress-proxy"];
for (const n of [
  ...passedThrough(fetcher?.environment),
  ...passedThrough(egress?.environment),
])
  check(
    !exampleSecrets.has(n),
    `${n} is a secret given to fetcher or egress-proxy`,
  );

if (errors.length) {
  process.stderr.write(`${errors.join("\n")}\n`);
  process.exit(1);
}
process.stdout.write("deploy parity ok\n");
