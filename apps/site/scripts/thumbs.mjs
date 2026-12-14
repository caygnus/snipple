import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const dir = join(here, "../src/assets/thumbs");
const sharp = createRequire(
  createRequire(join(here, "x")).resolve("astro/package.json"),
)("sharp");

const small = [
  "noodles",
  "finance",
  "tomato",
  "pastaplace",
  "cafe",
  "bakery",
  "stretch",
  "stocks",
  "cacio",
];
const large = ["noodles", "pastaplace", "stretch"];

const out = (name, suffix, w, h, quality) =>
  sharp(join(dir, `${name}.webp`))
    .resize(w, h, { fit: "cover", kernel: "lanczos3" })
    .webp({ quality, effort: 6, smartSubsample: true })
    .toFile(join(dir, `${name}.${suffix}.webp`));

await Promise.all([
  ...small.map((n) => out(n, "s", 108, 144, 82)),
  ...large.map((n) => out(n, "l", 360, 480, 75)),
]);
