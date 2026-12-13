import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

interface Manifest {
  manifest_version: number;
  permissions?: string[];
  host_permissions?: string[];
  optional_host_permissions?: string[];
  content_scripts?: unknown[];
  key?: string;
  browser_specific_settings?: {
    gecko?: { id?: string; strict_min_version?: string };
  };
}

const read = (build: string): Manifest =>
  JSON.parse(
    readFileSync(
      new URL(`../.output/${build}/manifest.json`, import.meta.url),
      "utf8",
    ),
  ) as Manifest;

const builds = { chrome: read("chrome-mv3"), firefox: read("firefox-mv3") };

describe("built manifests", () => {
  it("have exactly the five permissions", () => {
    for (const manifest of Object.values(builds)) {
      expect(manifest.manifest_version).toBe(3);
      expect([...(manifest.permissions ?? [])].sort()).toEqual([
        "activeTab",
        "contextMenus",
        "identity",
        "scripting",
        "storage",
      ]);
      expect(manifest.content_scripts).toBeUndefined();
    }
  });

  it("no build has host permissions", () => {
    for (const manifest of Object.values(builds)) {
      expect(manifest.host_permissions).toBeUndefined();
      expect(manifest.optional_host_permissions).toBeUndefined();
    }
  });

  it("dev build pins ids", () => {
    expect(builds.chrome.key).toBeTruthy();
    expect(builds.firefox.browser_specific_settings?.gecko).toEqual({
      id: "snipple@snipple.extension",
      strict_min_version: "140.0",
    });
  });
});
