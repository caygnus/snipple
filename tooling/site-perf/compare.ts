import { $ } from "bun";
import { existsSync } from "node:fs";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { parseArgs } from "node:util";
import {
  chromium,
  type Browser,
  type BrowserContext,
  type Page,
} from "playwright-core";
import { chromePath } from "./config.ts";
import {
  effects,
  type Effect,
  type Mode,
  type Theme,
  type ViewportName,
} from "./effects.ts";
import { desktop, mobile, type Profile } from "./lib.ts";

interface Frame {
  label: string;
  png: Buffer;
  samples?: Sample[];
}
interface Sample {
  sel: string;
  i: number;
  rect: number[];
  transform: string;
}
interface ComposedFrame {
  label: string;
  maxDelta: number;
  diffPx: number;
  sizeMismatch: boolean;
}
interface Result {
  effect: string;
  config: string;
  status: "ok" | "DIFF" | "ERROR";
  frames: number;
  maxDelta: number;
  diffPx: number;
  rectDevPx?: number;
  rotDevDeg?: number;
  note: string;
  image?: string;
}
interface Config {
  profile: Profile;
  theme: Theme;
  mode: Mode;
  key: string;
}
type Side = "old" | "new";
type Pages = Record<Side, Page>;

const FREEZE_MS = 20_000;
const SETTLE_MS = 1500;
const DIFF_PX = 30;
const DEV_LIMIT = 1;

const { values } = parseArgs({
  options: {
    old: { type: "string", default: "origin/main" },
    new: { type: "string", default: "." },
    effects: { type: "string" },
    configs: { type: "string" },
    out: { type: "string", default: ".scratch/site-compare" },
    json: { type: "boolean", default: false },
    list: { type: "boolean", default: false },
  },
});

const profiles: Record<ViewportName, Profile> = { desktop, mobile };
const out = resolve(values.out);
const only = (flag: string | undefined) =>
  flag
    ?.split(",")
    .map((s) => s.trim())
    .filter(Boolean);
const wantedEffects = only(values.effects);
const wantedConfigs = only(values.configs);

const configsOf = (effect: Effect): Config[] =>
  (effect.viewports ?? ["desktop", "mobile"]).flatMap((v) =>
    (effect.themes ?? ["light", "dark"]).flatMap((theme) =>
      (effect.modes ?? ["default"]).map((mode) => ({
        profile: profiles[v],
        theme,
        mode,
        key: `${v}-${theme}-${mode}`,
      })),
    ),
  );

const selected = effects.filter(
  (e) =>
    !wantedEffects ||
    wantedEffects.some((w) => e.id === w || e.id.startsWith(w)),
);
if (values.list) {
  for (const e of effects)
    console.log(`${e.id}\t${e.kind}\t${configsOf(e).length} configs`);
  process.exit(0);
}
if (selected.length === 0)
  throw new Error("no effect matches --effects; see --list");

const log = (msg: string) => process.stderr.write(`${msg}\n`);

const resolveBuild = async (
  spec: string,
  label: Side,
  scratch: string,
): Promise<string> => {
  const dir = resolve(spec);
  if (existsSync(join(dir, "index.html"))) return dir;
  if (existsSync(join(dir, "apps/site/package.json"))) {
    log(`building ${label} from ${dir}`);
    await $`bun run --cwd ${join(dir, "apps/site")} build`.quiet();
    return join(dir, "apps/site/dist");
  }
  const tree = join(scratch, `${label}-tree`);
  log(`building ${label} from git ref ${spec}`);
  await $`git worktree add --detach ${tree} ${spec}`.quiet();
  try {
    await $`bun install --frozen-lockfile`.cwd(tree).quiet();
    await $`bun run --cwd ${join(tree, "apps/site")} build`.quiet();
    const kept = join(scratch, label);
    await $`cp -R ${join(tree, "apps/site/dist")} ${kept}`;
    return kept;
  } finally {
    await $`git worktree remove --force ${tree}`.quiet().nothrow();
  }
};

const serve = (dist: string) =>
  Bun.serve({
    port: 0,
    hostname: "127.0.0.1",
    async fetch(req) {
      const path = decodeURIComponent(new URL(req.url).pathname);
      for (const candidate of [
        path,
        `${path}.html`,
        join(path, "index.html"),
      ]) {
        const file = resolve(dist, `.${candidate}`);
        if (!file.startsWith(dist) || file === dist) continue;
        const handle = Bun.file(file);
        if ((await handle.exists()) && !candidate.endsWith("/"))
          return new Response(handle);
      }
      return new Response(Bun.file(join(dist, "404.html")), { status: 404 });
    },
  });

const openPage = async (
  browser: Browser,
  base: string,
  c: Config,
  path: string,
) => {
  const context = await browser.newContext({
    viewport: { width: c.profile.width, height: c.profile.height },
    deviceScaleFactor: 1,
    isMobile: c.profile.touch,
    hasTouch: c.profile.touch,
    colorScheme: c.theme,
    reducedMotion: c.mode === "reduced" ? "reduce" : "no-preference",
  });
  const saved = [
    `localStorage.setItem("snipple-theme", ${JSON.stringify(c.theme)})`,
  ];
  if (c.mode === "off")
    saved.push(`localStorage.setItem("snipple-motion", "off")`);
  await context.addInitScript(`try { ${saved.join("; ")}; } catch {}`);
  await context.addInitScript({ path: join(import.meta.dir, "browser.js") });
  const page = await context.newPage();
  const cdp = await context.newCDPSession(page);
  await cdp.send("Animation.enable");
  await cdp.send("Animation.setPlaybackRate", { playbackRate: 0 });
  const load = async () => {
    await page.goto(`${base}${path}`, { waitUntil: "load" });
    await page.evaluate("document.fonts.ready.then(() => true)");
    await page.waitForTimeout(SETTLE_MS);
  };
  await load();
  return { page, context, reload: load };
};

const shoot = async (page: Page, capture: string | undefined) =>
  !capture || capture === "viewport"
    ? page.screenshot()
    : page.locator(capture).first().screenshot();

const bringToCenter = async (page: Page, selector: string) => {
  await page.evaluate(
    `document.querySelector(${JSON.stringify(selector)}).scrollIntoView({ block: "center" })`,
  );
  await page.waitForTimeout(500);
};

const settle = async (page: Page) => {
  await page.evaluate(`__perf.settle(${FREEZE_MS})`);
};

const capture = async (page: Page, effect: Effect): Promise<Frame[]> => {
  const frames: Frame[] = [];
  if (effect.kind === "time") {
    await bringToCenter(page, effect.target);
    for (const t of effect.times) {
      await page.evaluate(`__perf.seek(${t})`);
      frames.push({ label: `${t}ms`, png: await shoot(page, effect.target) });
    }
  } else if (effect.kind === "scroll") {
    await page.evaluate("scrollTo(0, 0)");
    await page.waitForTimeout(300);
    const top = await page.evaluate<number>(
      `document.querySelector(${JSON.stringify(effect.anchor)}).getBoundingClientRect().top + scrollY`,
    );
    for (const off of effect.offsets) {
      await page.evaluate(`scrollTo(0, ${Math.round(top + off)})`);
      await page.waitForTimeout(700);
      await settle(page);
      frames.push({
        label: `${off}px`,
        png: await shoot(page, effect.capture),
      });
    }
  } else if (effect.kind === "pointer") {
    await bringToCenter(page, effect.target);
    const box = await page.locator(effect.target).first().boundingBox();
    if (!box) throw new Error(`no box for ${effect.target}`);
    await page.mouse.move(1, 1);
    for (const point of effect.moves) {
      if ("leave" in point) await page.mouse.move(1, 1, { steps: 10 });
      else
        await page.mouse.move(
          box.x + point.x * box.width,
          box.y + point.y * box.height,
          { steps: 10 },
        );
      if (!("leave" in point) && point.press) {
        await page.mouse.down();
        await page.waitForTimeout(300);
        await settle(page);
        frames.push({
          label: "press",
          png: await shoot(page, effect.capture),
          samples: await sample(page, effect.watch),
        });
        await page.mouse.up();
      }
      await page.waitForTimeout(1500);
      await settle(page);
      frames.push({
        label: "leave" in point ? "leave" : `${point.x},${point.y}`,
        png: await shoot(page, effect.capture),
        samples: await sample(page, effect.watch),
      });
    }
  } else {
    await settle(page);
    frames.push({ label: "start", png: await shoot(page, effect.capture) });
    for (const step of effect.steps) {
      if (step.do === "hover")
        await page.locator(step.selector).first().hover();
      else if (step.do === "click")
        await page.locator(step.selector).first().click();
      else await page.keyboard.press(step.key ?? "Enter");
      await page.waitForTimeout(effect.wait ?? 700);
      await settle(page);
      frames.push({
        label: `${step.do} ${step.selector.slice(0, 18)}`,
        png: await shoot(page, effect.capture),
      });
    }
  }
  return frames;
};

const sample = async (page: Page, selectors: string[]) =>
  page.evaluate<Sample[]>(`__perf.sample(${JSON.stringify(selectors)})`);

const deg = (r: number) => (r * 180) / Math.PI;
const clamp = (v: number) => Math.max(-1, Math.min(1, v));

const angles = (css: string): number[] => {
  const n = css.match(/-?\d*\.?\d+(?:e[+-]?\d+)?/gu)?.map(Number) ?? [];
  const at = (i: number) => n[i] ?? 0;
  if (css.startsWith("matrix3d") && n.length === 16) {
    return [
      deg(Math.asin(clamp(at(6)))),
      deg(Math.asin(clamp(-at(2)))),
      deg(Math.atan2(at(1), at(0))),
    ];
  }
  if (css.startsWith("matrix(") && n.length === 6)
    return [0, 0, deg(Math.atan2(at(1), at(0)))];
  return [0, 0, 0];
};

const deviation = (a: Sample[] | undefined, b: Sample[] | undefined) => {
  let rect = 0;
  let rot = 0;
  if (!a || !b) return { rect, rot };
  if (a.length !== b.length) return { rect: Infinity, rot: Infinity };
  for (const [i, s] of a.entries()) {
    const t = b[i];
    if (!t) continue;
    for (const [k, v] of s.rect.entries())
      rect = Math.max(rect, Math.abs(v - (t.rect[k] ?? 0)));
    const [x, y] = [angles(s.transform), angles(t.transform)];
    for (const [k, v] of x.entries())
      rot = Math.max(rot, Math.abs(v - (y[k] ?? 0)));
  }
  return { rect, rot };
};

const compare = async (
  composer: Page,
  effect: Effect,
  config: Config,
  olds: Frame[],
  news: Frame[],
): Promise<Result> => {
  const n = Math.min(olds.length, news.length);
  const payload = {
    olds: olds.slice(0, n).map((f) => f.png.toString("base64")),
    news: news.slice(0, n).map((f) => f.png.toString("base64")),
    labels: olds.slice(0, n).map((f) => f.label),
    cell: 360,
    cols: 8,
  };
  const composed = await composer.evaluate<{
    png: string;
    frames: ComposedFrame[];
  }>(`__perf.compose(${JSON.stringify(payload)})`);
  const image = join(out, effect.id, `${config.key}.png`);
  await mkdir(join(out, effect.id), { recursive: true });
  await writeFile(image, Buffer.from(composed.png, "base64"));
  const maxDelta = Math.max(0, ...composed.frames.map((f) => f.maxDelta));
  const diffPx = Math.max(0, ...composed.frames.map((f) => f.diffPx));
  let rectDevPx = 0;
  let rotDevDeg = 0;
  for (let i = 0; i < n; i++) {
    const d = deviation(olds[i]?.samples, news[i]?.samples);
    rectDevPx = Math.max(rectDevPx, d.rect);
    rotDevDeg = Math.max(rotDevDeg, d.rot);
  }
  const moves = effect.kind === "pointer";
  const resized = composed.frames
    .filter((f) => f.sizeMismatch)
    .map((f) => f.label);
  const failed =
    diffPx > (effect.tolerancePx ?? DIFF_PX) ||
    resized.length > 0 ||
    (moves && (rectDevPx > DEV_LIMIT || rotDevDeg > DEV_LIMIT));
  return {
    effect: effect.id,
    config: config.key,
    status: failed ? "DIFF" : "ok",
    frames: n,
    maxDelta,
    diffPx,
    ...(moves
      ? {
          rectDevPx: Math.round(rectDevPx * 10) / 10,
          rotDevDeg: Math.round(rotDevDeg * 10) / 10,
        }
      : {}),
    note:
      (olds.length === news.length
        ? ""
        : `frame count ${olds.length} vs ${news.length}; `) +
      (resized.length ? `size differs at ${resized.join(", ")}` : ""),
    image,
  };
};

const runGroup = async (
  browser: Browser,
  composer: Page,
  bases: Record<Side, string>,
  config: Config,
  path: string,
  group: Effect[],
): Promise<Result[]> => {
  const results: Result[] = [];
  const opened = {
    old: await openPage(browser, bases.old, config, path),
    new: await openPage(browser, bases.new, config, path),
  };
  const pages: Pages = { old: opened.old.page, new: opened.new.page };
  const contexts: BrowserContext[] = [opened.old.context, opened.new.context];
  try {
    for (const effect of group) {
      log(`${effect.id} ${config.key}`);
      try {
        if (
          effect.fresh ||
          effect.kind === "pointer" ||
          effect.kind === "state"
        ) {
          await Promise.all([opened.old.reload(), opened.new.reload()]);
        }
        const olds = await capture(pages.old, effect);
        const news = await capture(pages.new, effect);
        results.push(await compare(composer, effect, config, olds, news));
      } catch (error) {
        results.push({
          effect: effect.id,
          config: config.key,
          status: "ERROR",
          frames: 0,
          maxDelta: 0,
          diffPx: 0,
          note:
            error instanceof Error
              ? (error.message.split("\n")[0] ?? "")
              : String(error),
        });
      }
    }
  } finally {
    await Promise.all(contexts.map(async (c) => c.close()));
  }
  return results;
};

const report = (results: Result[], oldSpec: string, newSpec: string) => {
  const bad = results.filter((r) => r.status !== "ok");
  const lines = [
    `# Site effects: old \`${oldSpec}\` vs new \`${newSpec}\``,
    "",
    `${results.length} comparisons, ${bad.length} to explain. maxDelta is the largest channel change (0-255); diffPx counts pixels that changed by more than 32; rectDevPx and rotDevDeg are the largest position and rotation deviation of the watched elements.`,
    "",
    "| effect | config | status | frames | maxDelta | diffPx | rectDevPx | rotDevDeg | note |",
    "|---|---|---|---|---|---|---|---|---|",
    ...results.map(
      (r) =>
        `| ${r.effect} | ${r.config} | ${r.status} | ${r.frames} | ${r.maxDelta} | ${r.diffPx} | ${r.rectDevPx ?? "-"} | ${r.rotDevDeg ?? "-"} | ${r.note} |`,
    ),
    "",
    "Filmstrips: `<effect>/<config>.png`, rows old, new, diff (red = changed).",
  ];
  return lines.join("\n");
};

await mkdir(out, { recursive: true });
const scratch = await mkdtemp(join(tmpdir(), "site-compare-"));
const servers: ReturnType<typeof serve>[] = [];
let browser: Browser | undefined;
try {
  const dists = {
    old: await resolveBuild(values.old, "old", scratch),
    new: await resolveBuild(values.new, "new", scratch),
  };
  servers.push(serve(dists.old), serve(dists.new));
  const bases = {
    old: `http://127.0.0.1:${servers[0]?.port}`,
    new: `http://127.0.0.1:${servers[1]?.port}`,
  };
  browser = await chromium.launch({
    executablePath: chromePath,
    headless: true,
  });
  const composer = await browser.newPage();
  await composer.addScriptTag({ path: join(import.meta.dir, "browser.js") });

  const groups = new Map<
    string,
    { config: Config; path: string; list: Effect[] }
  >();
  for (const effect of selected) {
    for (const config of configsOf(effect)) {
      if (wantedConfigs && !wantedConfigs.some((w) => config.key.includes(w)))
        continue;
      const path = effect.url ?? "/";
      const id = `${config.key} ${path}`;
      groups.set(id, {
        config,
        path,
        list: [...(groups.get(id)?.list ?? []), effect],
      });
    }
  }
  const results: Result[] = [];
  for (const { config, path, list } of groups.values()) {
    results.push(
      ...(await runGroup(browser, composer, bases, config, path, list)),
    );
  }
  const text = report(results, values.old, values.new);
  await writeFile(join(out, "report.md"), `${text}\n`);
  await writeFile(join(out, "report.json"), JSON.stringify(results, null, 2));
  if (values.json) console.log(JSON.stringify(results, null, 2));
  else console.log(text);
  log(`wrote ${out}`);
} finally {
  await browser?.close();
  for (const s of servers) await s.stop();
  await rm(scratch, { recursive: true, force: true });
  await $`git worktree prune`.quiet().nothrow();
}
