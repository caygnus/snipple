import { $, Glob } from "bun";
import { cp, mkdir, rm } from "node:fs/promises";
import { siteUrl } from "../site/src/data/site.ts";
import {
  androidCert,
  androidPackage,
  apiUrl,
  posthogHost,
  supabaseUrl,
  webEnv,
} from "./src/config.ts";

const origin = (url: string): string => new URL(url).origin;

await rm("dist", { recursive: true, force: true });
await $`bun run --cwd ../site build`;
await $`bun run --cwd ../web build`.env({
  ...webEnv,
  PUBLIC_BASE_PATH: "/app",
});
await cp("../site/dist", "dist", { recursive: true });
await cp("../web/build", "dist/app", { recursive: true });

if (androidCert) {
  await mkdir("dist/.well-known", { recursive: true });
  await Bun.write(
    "dist/.well-known/assetlinks.json",
    JSON.stringify([
      {
        relation: ["delegate_permission/common.handle_all_urls"],
        target: {
          namespace: "android_app",
          package_name: androidPackage,
          sha256_cert_fingerprints: androidCert
            .split(",")
            .map((fingerprint) => fingerprint.trim().toUpperCase()),
        },
      },
    ]),
  );
}

// adapter-static's pages start the app with an inline script; the CSP allows exactly those by hash.
const scriptHashes = new Set<string>();
for await (const file of new Glob("**/*.html").scan("dist/app")) {
  let body = "";
  await new HTMLRewriter()
    .on("script:not([src])", {
      text(chunk) {
        body += chunk.text;
        if (!chunk.lastInTextNode) return;
        scriptHashes.add(
          `'sha256-${new Bun.CryptoHasher("sha256").update(body).digest("base64")}'`,
        );
        body = "";
      },
    })
    .transform(new Response(await Bun.file(`dist/app/${file}`).text()))
    .text();
}

const csp = [
  "default-src 'self'",
  `script-src 'self' ${[...scriptHashes].join(" ")}`,
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data: https:",
  "font-src 'self' data:",
  `connect-src 'self' ${origin(apiUrl)} ${origin(supabaseUrl)} ${origin(posthogHost)}`,
  "frame-ancestors 'none'",
  "base-uri 'self'",
  "form-action 'self'",
  "object-src 'none'",
].join("; ");

const docsMarkdown = [...new Glob("docs/*.md").scanSync("dist")]
  .map((file) => file.slice("docs/".length, -".md".length))
  .toSorted()
  .map(
    (slug) => `/docs/${slug}.md
  Link: <${siteUrl}/docs/${slug}>; rel="canonical"`,
  )
  .join("\n\n");

await Bun.write(
  "dist/_headers",
  `/*
  Strict-Transport-Security: max-age=31536000; includeSubDomains
  X-Content-Type-Options: nosniff
  Referrer-Policy: strict-origin-when-cross-origin

/app/*
  Content-Security-Policy: ${csp}

/docs/*.md
  Content-Type: text/markdown; charset=utf-8
  X-Robots-Tag: noindex

${docsMarkdown}
`,
);
