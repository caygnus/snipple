import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "wxt";

import { buildConfig } from "./src/config";

const { storeBuild } = buildConfig;

// Public half only: pins the dev extension ID and its Google redirect URL. The private key was discarded.
const DEV_KEY =
  "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA5zY9/VQuqPkeb5xMFc+GxQ2umVBXrhEtDJTYe65brUtQmcJsTSEXV4ouAa45MgoQc5WiX7IV3xmZAb/lSJ02/DhWY2R9qJ67JpzUoKecjKiSeyO6Uuxm5MQJg03Re0XY4/nY9pK+5/COI2QNbxNTY9I9AXe4KdyLR2QcMiTQQnrPCqQt24dqi44I8R7izdPRdk6V2c3XNAac9yC16+Ct22Sb93BcwJq25dJHI2wwLrf4pW7A9fPZRe5Lhor5lKI3ObKCRIXL8pqBUAqtYnWKYBW+Wb66guH1qOYAPdsNhvUI8H1YWDvBFhmMcVYKmtBHrXAvNTVINMQ9/rkyKLR5PwIDAQAB";

export default defineConfig({
  srcDir: "src",
  modules: ["@wxt-dev/module-svelte"],
  manifestVersion: 3,
  outDirTemplate: `{{browser}}-mv{{manifestVersion}}{{modeSuffix}}${storeBuild ? "-store" : ""}`,
  zip: {
    artifactTemplate: "snipple-{{version}}-{{browser}}.zip",
    sourcesTemplate: "snipple-{{version}}-sources.zip",
    sourcesRoot: "../..",
    includeSources: [
      "apps/extension/{src,store}/**",
      "apps/extension/{package.json,wxt.config.ts,tsconfig.json,vitest.config.ts,.env.example}",
      "packages/ui/{src/**,package.json,tsconfig.json}",
      "packages/api-client/{src/**,package.json,tsconfig.json}",
      "package.json",
      "bun.lock",
      "turbo.json",
      "mise.toml",
    ],
  },
  vite: () => ({ plugins: [tailwindcss()] }),
  manifest: ({ browser }) => ({
    name: "Snipple",
    permissions: [
      "activeTab",
      "contextMenus",
      "identity",
      "scripting",
      "storage",
    ],
    ...(browser === "firefox"
      ? {
          browser_specific_settings: {
            gecko: {
              id: "snipple@snipple.extension",
              strict_min_version: "140.0",
              ...(storeBuild
                ? {
                    data_collection_permissions: {
                      required: [
                        "authenticationInfo",
                        "browsingActivity",
                        "personallyIdentifyingInfo",
                        "websiteContent",
                      ],
                    },
                  }
                : {}),
            },
          },
        }
      : storeBuild
        ? {}
        : { key: DEV_KEY }),
  }),
});
