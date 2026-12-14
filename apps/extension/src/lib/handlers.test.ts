import { fakeBrowser } from "wxt/testing/fake-browser";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { handleMessage } from "./handlers";
import type { Capture } from "./messages";

vi.mock("./auth", () => ({
  getAccessToken: vi.fn().mockResolvedValue("tok"),
}));

const executeScript = vi.spyOn(browser.scripting, "executeScript");

beforeEach(async () => {
  fakeBrowser.reset();
  executeScript.mockReset();
  vi.spyOn(browser.action, "setBadgeText").mockResolvedValue();
  await storage.setItem("local:server", {
    baseUrl: "https://sb.test",
    config: { supabase_url: "https://ref.supabase.co", supabase_anon_key: "k" },
  });
});

describe("handleMessage", () => {
  it("capture runs the extractor in the tab", async () => {
    const capture: Capture = { url: "https://a.test/x", isPost: true };
    executeScript.mockResolvedValue([{ result: capture }] as never);
    expect(await handleMessage({ type: "capture", tabId: 7 })).toEqual(capture);
    expect(executeScript).toHaveBeenCalledWith({
      target: { tabId: 7 },
      files: ["/extract.js"],
    });
  });

  it("save returns the SaveState", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        Response.json({
          item: { id: "i1", saved_at: "2026-03-03T10:00:00Z" },
          duplicate: false,
          requeued: false,
          restored: false,
        }),
      ),
    );
    const reply = await handleMessage({
      type: "save",
      tabId: 7,
      capture: { url: "https://a.test/x", isPost: true },
    });
    expect(reply).toMatchObject({ phase: "saved", itemId: "i1" });
  });
});
