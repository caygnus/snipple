import { fakeBrowser } from "wxt/testing/fake-browser";
import { beforeEach, describe, expect, it, vi } from "vitest";

import * as audioModule from "./audio";
import type { Capture, SaveState } from "./messages";
import { captureTab, saveTab, saveUrl } from "./save";
import { fetchMedia } from "../extract/media";

vi.mock("./auth", () => ({
  getAccessToken: vi.fn().mockResolvedValue("tok"),
}));
vi.mock("./audio", async (orig) => ({
  ...(await orig<typeof audioModule>()),
  wantsAudio: (c: Capture) => c.media?.some((m) => m.kind === "audio") ?? false,
}));

const item = {
  id: "i1",
  saved_at: "2026-03-03T10:00:00Z",
};
const ok = (extra = {}) => ({
  item,
  duplicate: false,
  requeued: false,
  restored: false,
  ...extra,
});
const reply = (status: number, body: unknown = {}) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json" },
  });

const fetchMock = vi.fn<typeof fetch>();
const executeScript = vi.spyOn(browser.scripting, "executeScript");
const setBadgeText = vi.spyOn(browser.action, "setBadgeText");
const sent = () => fetchMock.mock.calls.map(([r]) => r as Request);
const post = { url: "https://a.test/x", isPost: true } satisfies Capture;
const withAudio = {
  ...post,
  platform: "linkedin",
  media: [{ kind: "audio", url: "https://cdn.test/a.m4a" }],
  frame: "data:image/jpeg;base64,AAAA",
} satisfies Capture;

const state = async (tabId: number) =>
  storage.getItem<SaveState>(`session:save:${tabId}`);

beforeEach(async () => {
  fakeBrowser.reset();
  fetchMock.mockReset();
  vi.stubGlobal("fetch", fetchMock);
  executeScript.mockReset().mockResolvedValue([] as never);
  setBadgeText.mockReset().mockResolvedValue();
  await storage.setItem("local:server", {
    baseUrl: "https://sb.test",
    config: { supabase_url: "https://ref.supabase.co", supabase_anon_key: "k" },
  });
});

describe("save flow", () => {
  it("saves a url with one createItem call, then state and badge say saved", async () => {
    fetchMock.mockResolvedValue(reply(201, ok()));
    const s = await saveUrl("https://www.instagram.com/reel/ABC/", 7);
    const [req] = sent();
    expect(sent()).toHaveLength(1);
    expect(req?.method).toBe("POST");
    expect(req?.url).toBe("https://sb.test/v1/items");
    expect(req?.headers.get("Authorization")).toBe("Bearer tok");
    expect(await req?.json()).toEqual({
      url: "https://www.instagram.com/reel/ABC/",
      source: "extension",
    });
    expect(s.phase).toBe("saved");
    expect((await state(7))?.phase).toBe("saved");
    expect(setBadgeText).toHaveBeenLastCalledWith({ tabId: 7, text: "✓" });
  });

  it("carries saved_at and the duplicate and requeued flags", async () => {
    fetchMock.mockResolvedValue(
      reply(200, ok({ duplicate: true, requeued: false, restored: true })),
    );
    expect(await saveTab(7, post, {})).toMatchObject({
      phase: "saved",
      itemId: "i1",
      savedAt: "2026-03-03T10:00:00Z",
      duplicate: true,
      requeued: false,
      withAudio: false,
    });
  });

  it("retries a 413 upload once as createItem", async () => {
    executeScript.mockResolvedValue([
      { result: { base64: "AAAA", type: "audio/mp4" } },
    ] as never);
    fetchMock
      .mockResolvedValueOnce(reply(413, { code: "audio_too_large" }))
      .mockResolvedValueOnce(reply(201, ok()));
    const s = await saveTab(7, withAudio, {});
    const [first, second] = sent();
    expect(first?.url).toBe("https://sb.test/v1/items/upload");
    expect(second?.url).toBe("https://sb.test/v1/items");
    expect(second?.headers.get("content-type")).toContain("application/json");
    expect(s).toMatchObject({ phase: "saved", withAudio: false });
  });

  it("a 401 ends as signed_out with the ! badge", async () => {
    fetchMock.mockResolvedValue(reply(401, { code: "unauthorized" }));
    expect(await saveTab(7, post, {})).toMatchObject({
      phase: "error",
      code: "signed_out",
    });
    expect(setBadgeText).toHaveBeenLastCalledWith({ tabId: 7, text: "!" });
  });

  it("a refused injection still saves the tab url", async () => {
    executeScript.mockRejectedValue(new Error("Cannot access"));
    vi.spyOn(browser.tabs, "get").mockResolvedValue({
      url: "https://example.com/a",
    } as never);
    const c = await captureTab(7);
    expect(c).toEqual({
      url: "https://example.com/a",
      isPost: true,
      restricted: true,
    });
    fetchMock.mockResolvedValue(reply(201, ok()));
    await saveTab(7, c, {});
    expect(sent()).toHaveLength(1);
    expect(await sent()[0]?.json()).toEqual({
      url: "https://example.com/a",
      source: "extension",
    });
  });

  it("a non-http url ends as unsupported_page with no request", async () => {
    expect(await saveUrl("javascript:alert(1)", 7)).toMatchObject({
      phase: "error",
      code: "unsupported_page",
    });
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("a url too long for 2048 is rejected without a request", async () => {
    const url = `https://a.test/${"a".repeat(2100)}`;
    expect(await saveTab(7, { url, isPost: true }, {})).toMatchObject({
      phase: "error",
      code: "rejected",
    });
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("fetches the audio in the page and uploads it with a media type the server accepts", async () => {
    executeScript.mockResolvedValue([
      { result: { base64: "AAAA", type: "application/octet-stream" } },
    ] as never);
    fetchMock.mockResolvedValue(reply(201, ok()));
    const s = await saveTab(7, withAudio, { note: "n" });
    expect(executeScript).toHaveBeenCalledTimes(1);
    expect(executeScript).toHaveBeenCalledWith({
      target: { tabId: 7 },
      func: fetchMedia,
      args: ["https://cdn.test/a.m4a", audioModule.MAX_AUDIO_BYTES],
    });
    expect(sent()).toHaveLength(1);
    const form = await sent()[0]?.formData();
    const audio = form?.get("audio") as File;
    expect(audio.type).toBe("audio/mp4");
    expect(audio.size).toBe(3);
    expect(typeof form?.get("meta")).toBe("string");
    expect(JSON.parse(form?.get("meta") as string)).toMatchObject({
      url: "https://a.test/x",
      source: "extension",
      note: "n",
    });
    const frames = form?.getAll("frames") as File[];
    expect(frames.map((f) => f.type)).toEqual(["image/jpeg"]);
    expect(s).toMatchObject({ phase: "saved", withAudio: true });
  });

  it("falls back to createItem when the page cannot give the audio", async () => {
    executeScript.mockResolvedValue([
      { result: { error: "too_large" } },
    ] as never);
    fetchMock.mockResolvedValue(reply(201, ok()));
    await saveTab(7, withAudio, {});
    expect(sent().map((r) => r.url)).toEqual(["https://sb.test/v1/items"]);
  });

  it("saves from the context menu without a tab: no state, no badge", async () => {
    fetchMock.mockResolvedValue(reply(201, ok()));
    expect((await saveUrl("https://a.test/x")).phase).toBe("saved");
    expect(sent()).toHaveLength(1);
    expect(await browser.storage.session.get(null)).toEqual({});
    expect(setBadgeText).not.toHaveBeenCalled();
  });

  it("never logs capture text or the token", async () => {
    const spies = (["log", "info", "warn", "error", "debug"] as const).map(
      (k) => vi.spyOn(console, k).mockImplementation(() => {}),
    );
    fetchMock.mockResolvedValue(reply(500));
    await saveTab(7, { ...post, text: "secret caption" }, {});
    const logged = JSON.stringify(spies.flatMap((s) => s.mock.calls));
    expect(logged).not.toContain("secret caption");
    expect(logged).not.toContain("tok");
    for (const s of spies) s.mockRestore();
  });
});
