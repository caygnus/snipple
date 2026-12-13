import { describe, expect, it } from "vitest";

const files = import.meta.glob(
  ["/src/**/*.svelte", "../../../packages/ui/src/**/*.svelte"],
  { query: "?raw", import: "default", eager: true },
);

describe("svelte sources", () => {
  it("render no raw html", () => {
    expect(
      Object.entries(files)
        .filter(([, source]) => source.includes("{@html"))
        .map(([path]) => path),
    ).toEqual([]);
  });

  it("finds apps/web svelte files", () => {
    expect(Object.keys(files).some((path) => path.startsWith("/src/"))).toBe(
      true,
    );
  });

  it("resolves the packages/ui path", () => {
    const ui = import.meta.glob("../../../packages/ui/package.json", {
      query: "?raw",
      eager: true,
    });
    expect(Object.keys(ui)).toHaveLength(1);
  });
});
