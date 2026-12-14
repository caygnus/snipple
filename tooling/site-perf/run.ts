import { $, Glob } from "bun";
import { gzipSync } from "node:zlib";
import { join } from "node:path";
import process from "node:process";
import { chromePath } from "./config.ts";
import {
  chromium,
  type Browser,
  type CDPSession,
  type Page,
} from "playwright-core";

interface Profile {
  name: "desktop" | "mobile";
  width: number;
  height: number;
  scale: number;
  touch: boolean;
}
interface Counters {
  layouts: number;
  recalcs: number;
  taskMs: number;
}
interface Row {
  scenario: string;
  fps?: number;
  over33?: number;
  layoutsPerS?: number;
  recalcsPerS?: number;
  taskMsPerS?: number;
  pointerLayouts?: number;
  pointerTaskMs?: number;
}

const root = join(import.meta.dir, "../..");
const siteDir = join(root, "apps/site");
const dist = join(siteDir, "dist");
const asJson = process.argv.includes("--json");

const desktop: Profile = {
  name: "desktop",
  width: 1440,
  height: 900,
  scale: 2,
  touch: false,
};
const mobile: Profile = {
  name: "mobile",
  width: 390,
  height: 844,
  scale: 3,
  touch: true,
};

const freePort = async () => {
  const probe = Bun.serve({
    port: 0,
    hostname: "127.0.0.1",
    fetch: () => new Response(),
  });
  const { port } = probe;
  await probe.stop();
  if (port === undefined) throw new Error("no free port");
  return port;
};

const waitForServer = async (url: string) => {
  for (let i = 0; i < 150; i++) {
    if (
      await fetch(url).then(
        (r) => r.ok,
        () => false,
      )
    )
      return;
    await Bun.sleep(200);
  }
  throw new Error(`astro preview did not answer at ${url}`);
};

const buildBytes = async () => {
  const sum = { jsBytes: 0, jsGzip: 0, cssBytes: 0, cssGzip: 0 };
  for await (const file of new Glob("**/*.{js,css}").scan({ cwd: dist })) {
    const bytes = new Uint8Array(
      await Bun.file(join(dist, file)).arrayBuffer(),
    );
    const gzip = gzipSync(bytes).length;
    if (file.endsWith(".js")) {
      sum.jsBytes += bytes.length;
      sum.jsGzip += gzip;
    } else {
      sum.cssBytes += bytes.length;
      sum.cssGzip += gzip;
    }
  }
  return sum;
};

const counters = async (cdp: CDPSession): Promise<Counters> => {
  const { metrics } = await cdp.send("Performance.getMetrics");
  const by = new Map(metrics.map((m) => [m.name, m.value]));
  return {
    layouts: by.get("LayoutCount") ?? 0,
    recalcs: by.get("RecalcStyleCount") ?? 0,
    taskMs: (by.get("TaskDuration") ?? 0) * 1000,
  };
};

const measure = async (cdp: CDPSession, run: () => Promise<void>) => {
  const before = await counters(cdp);
  const start = performance.now();
  await run();
  const seconds = (performance.now() - start) / 1000;
  const after = await counters(cdp);
  return {
    seconds,
    layouts: after.layouts - before.layouts,
    recalcs: after.recalcs - before.recalcs,
    taskMs: after.taskMs - before.taskMs,
  };
};

const perSecond = (m: Awaited<ReturnType<typeof measure>>) => ({
  layoutsPerS: Math.round(m.layouts / m.seconds),
  recalcsPerS: Math.round(m.recalcs / m.seconds),
  taskMsPerS: Math.round(m.taskMs / m.seconds),
});

const open = async (
  browser: Browser,
  url: string,
  profile: Profile,
  cpu: number,
) => {
  const context = await browser.newContext({
    viewport: { width: profile.width, height: profile.height },
    deviceScaleFactor: profile.scale,
    isMobile: profile.touch,
    hasTouch: profile.touch,
  });
  const page = await context.newPage();
  const cdp = await context.newCDPSession(page);
  await cdp.send("Performance.enable");
  if (cpu !== 1)
    await cdp.send("Emulation.setCPUThrottlingRate", { rate: cpu });
  await page.goto(url, { waitUntil: "load" });
  await page.waitForTimeout(2500);
  await page.evaluate(`
    window.__frames = [];
    let last = performance.now();
    const tick = (t) => { window.__frames.push(t - last); last = t; requestAnimationFrame(tick); };
    requestAnimationFrame(tick);
  `);
  return { page, cdp, close: async () => context.close() };
};

const frameStats = async (page: Page, from: number) => {
  const all = await page.evaluate<number[]>("window.__frames");
  const frames = all.slice(from).filter((d) => d < 1000);
  const total = frames.reduce((a, b) => a + b, 0);
  return {
    fps: Math.round((10_000 * frames.length) / total) / 10,
    over33: frames.filter((d) => d > 33).length,
  };
};

const scrollPx = async (
  page: Page,
  cdp: CDPSession,
  profile: Profile,
  px: number,
) => {
  if (profile.touch) {
    await cdp.send("Input.synthesizeScrollGesture", {
      x: profile.width / 2,
      y: profile.height * 0.7,
      yDistance: -px,
      speed: 1800,
      gestureSourceType: "touch",
    });
    return;
  }
  await page.mouse.move(profile.width / 2, profile.height / 2);
  for (let done = 0; done < px; done += 100) {
    await page.mouse.wheel(0, 100);
    await page.waitForTimeout(16);
  }
};

const scrollMetrics = (page: Page) => ({
  y: async () => page.evaluate<number>("Math.round(scrollY)"),
  max: async () =>
    page.evaluate<number>(
      "document.documentElement.scrollHeight - innerHeight",
    ),
});

const scrollRun = async (
  browser: Browser,
  url: string,
  profile: Profile,
  cpu: number,
): Promise<Row> => {
  const { page, cdp, close } = await open(browser, url, profile, cpu);
  const at = scrollMetrics(page);
  const max = await at.max();
  const from = (await page.evaluate<number[]>("window.__frames")).length;
  let stalls = 0;
  const m = await measure(cdp, async () => {
    for (let y = await at.y(); y < max - 1 && stalls < 4;) {
      await scrollPx(page, cdp, profile, profile.height);
      await page.waitForTimeout(300);
      const next = await at.y();
      stalls = next > y ? 0 : stalls + 1;
      y = next;
    }
  });
  const result: Row = {
    scenario: `scroll ${profile.name} ${cpu}x`,
    ...(await frameStats(page, from)),
    ...perSecond(m),
  };
  await close();
  return result;
};

const idleRun = async (browser: Browser, url: string): Promise<Row[]> => {
  const { page, cdp, close } = await open(browser, url, desktop, 1);
  const max = await scrollMetrics(page).max();
  const rows: Row[] = [];
  for (const share of [0, 1 / 3, 2 / 3, 1]) {
    await page.evaluate(`scrollTo(0, ${Math.round(max * share)})`);
    await page.waitForTimeout(1200);
    const m = await measure(cdp, async () => page.waitForTimeout(3000));
    rows.push({
      scenario: `idle desktop at ${Math.round(share * 100)}%`,
      ...perSecond(m),
    });
  }
  await close();
  return rows;
};

const pointerRun = async (browser: Browser, url: string): Promise<Row> => {
  const { page, cdp, close } = await open(browser, url, desktop, 1);
  const m = await measure(cdp, async () => {
    for (let i = 0; i < 240; i++) {
      await page.mouse.move(
        300 + Math.sin(i / 10) * 400,
        400 + Math.cos(i / 7) * 250,
      );
      await page.waitForTimeout(8);
    }
  });
  await close();
  return {
    scenario: "pointermove hero x240",
    pointerLayouts: m.layouts,
    pointerTaskMs: Math.round(m.taskMs),
  };
};

if (!(await Bun.file(chromePath).exists())) {
  throw new Error(`Chrome not found at ${chromePath}; set CHROME_PATH`);
}
await $`bun run --cwd ${siteDir} build`.quiet();
const bytes = await buildBytes();
const port = await freePort();
const url = `http://127.0.0.1:${port}/`;
const astro = join(siteDir, "node_modules/.bin/astro");
const stopPreview = async () =>
  $`${astro} preview stop`.cwd(siteDir).quiet().nothrow();
await stopPreview();
const server = Bun.spawn(
  [astro, "preview", "--host", "127.0.0.1", "--port", String(port)],
  { cwd: siteDir, stdout: "ignore", stderr: "inherit" },
);
let browser: Browser | undefined;
try {
  await waitForServer(url);
  browser = await chromium.launch({
    executablePath: chromePath,
    headless: true,
    args: ["--enable-gpu-rasterization", "--ignore-gpu-blocklist"],
  });
  const rows: Row[] = [];
  for (const profile of [desktop, mobile]) {
    for (const cpu of [1, 4])
      rows.push(await scrollRun(browser, url, profile, cpu));
  }
  rows.push(...(await idleRun(browser, url)));
  rows.push(await pointerRun(browser, url));
  if (asJson) {
    console.log(JSON.stringify({ build: bytes, rows }, null, 2));
  } else {
    console.log(
      `build: js ${bytes.jsBytes} B (${bytes.jsGzip} gzip), css ${bytes.cssBytes} B (${bytes.cssGzip} gzip)`,
    );
    console.table(
      rows.map((r) => ({
        scenario: r.scenario,
        fps: r.fps ?? "-",
        "frames >33ms": r.over33 ?? "-",
        "layouts/s": r.layoutsPerS ?? "-",
        "recalcs/s": r.recalcsPerS ?? "-",
        "task ms/s": r.taskMsPerS ?? "-",
        "pointer layouts": r.pointerLayouts ?? "-",
        "pointer task ms": r.pointerTaskMs ?? "-",
      })),
    );
  }
} finally {
  await browser?.close();
  server.kill();
  await stopPreview();
}
