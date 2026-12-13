// Build-time only: imported by wxt.config.ts, never by an entrypoint.
const storeBuild = Boolean(process.env.SNIPPLE_STORE_BUILD);

if (storeBuild && !process.env.WXT_DEFAULT_SERVER_URL) {
  throw new Error("SNIPPLE_STORE_BUILD needs WXT_DEFAULT_SERVER_URL");
}
process.env.WXT_DEFAULT_SERVER_URL ??= "http://localhost:8080";

export const buildConfig = { storeBuild };
