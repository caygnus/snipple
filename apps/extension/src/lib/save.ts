import type { components } from "@snipple/api-client";

import { backgroundApi } from "./api";
import { audioHint, MAX_AUDIO_BYTES, wantsAudio } from "./audio";
import type { Capture, SaveErrorCode, SaveState } from "./messages";
import { planSave, toSaveError } from "./plan";
import { ensureServer, ServerError } from "./server";
import { fetchMedia } from "../extract/media";

type Req = components["schemas"]["CreateItemRequest"];
type Res = components["schemas"]["CreateItemResponse"];
interface Extra {
  note?: string;
  collectionId?: string;
}
type Outcome =
  | { ok: true; res: Res }
  | { ok: false; status: number | "network" };

const BADGE = { saving: "…", saved: "✓", error: "!" } as const;
const FRAME = /^data:(image\/(?:jpeg|png|webp));base64,(.+)$/;

const bytes = (base64: string): Uint8Array<ArrayBuffer> =>
  Uint8Array.from(atob(base64), (ch) => ch.codePointAt(0) ?? 0);

// The server takes audio/* or video/mp4 and rejects application/octet-stream.
const audioType = (declared: string): string => {
  const type = declared.split(";")[0]?.trim().toLowerCase() ?? "";
  return type.startsWith("audio/") || type === "video/mp4" ? type : "audio/mp4";
};

const frameBlob = (frame: string | undefined): Blob[] => {
  const m = frame ? FRAME.exec(frame) : null;
  return m?.[1] && m[2] ? [new Blob([bytes(m[2])], { type: m[1] })] : [];
};

const put = async (
  tabId: number | undefined,
  state: SaveState,
): Promise<SaveState> => {
  if (tabId === undefined) return state;
  await storage.setItem(`session:save:${tabId}`, state);
  await browser.action.setBadgeText({ tabId, text: BADGE[state.phase] });
  return state;
};

export const captureTab = async (tabId: number): Promise<Capture> => {
  try {
    const [r] = await browser.scripting.executeScript({
      target: { tabId },
      files: ["/extract.js"],
    });
    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- /extract.js returns a Capture
    const c = r?.result as Capture | undefined;
    if (c?.url) return c;
  } catch {
    // injection refused: fall through to the URL-only capture
  }
  const tab = await browser.tabs.get(tabId);
  return { url: tab.url ?? "", isPost: true, restricted: true };
};

const fetchAudio = async (
  tabId: number | undefined,
  c: Capture,
): Promise<Blob | null> => {
  const hint = wantsAudio(c) ? audioHint(c) : undefined;
  if (!hint || tabId === undefined) return null;
  try {
    const [r] = await browser.scripting.executeScript({
      target: { tabId },
      func: fetchMedia,
      args: [hint, MAX_AUDIO_BYTES],
    });
    const res = r?.result;
    return res && "base64" in res
      ? new Blob([bytes(res.base64)], { type: audioType(res.type) })
      : null;
  } catch {
    return null;
  }
};

const request = async (
  sent: Promise<{ data?: Res; response: Response }>,
): Promise<Outcome> => {
  try {
    const { data, response } = await sent;
    return data && response.ok
      ? { ok: true, res: data }
      : { ok: false, status: response.status };
  } catch {
    return { ok: false, status: "network" };
  }
};

const attempt = async (
  tabId: number | undefined,
  c: Capture,
  extra: Extra,
): Promise<{ code: SaveErrorCode } | { res: Res; withAudio: boolean }> => {
  const client = backgroundApi(await ensureServer());
  const create = async (body: Req) =>
    request(client.POST("/v1/items", { body }));

  let audio: Blob | null = null;
  if (c.restricted) {
    if (!/^https?:\/\//i.test(c.url)) return { code: "unsupported_page" };
  } else {
    audio = await fetchAudio(tabId, c);
  }
  let plan: ReturnType<typeof planSave>;
  try {
    plan = planSave(c, audio, frameBlob(audio ? c.frame : undefined), extra);
  } catch {
    return { code: "rejected" };
  }

  let out: Outcome;
  let withAudio = false;
  if (plan.kind === "create") {
    out = await create(plan.body);
  } else {
    const form = new FormData();
    form.append("meta", JSON.stringify(plan.meta));
    form.append("audio", plan.audio, "audio");
    for (const f of plan.frames) form.append("frames", f, "frame");
    out = await request(
      client.POST("/v1/items/upload", {
        // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the schema types the parts as strings; the browser sends the FormData as is
        body: form as never,
        bodySerializer: (b) => b,
      }),
    );
    withAudio = out.ok;
    if (!out.ok && (out.status === 413 || out.status === 415)) {
      out = await create(plan.meta);
    }
  }
  return out.ok
    ? { res: out.res, withAudio }
    : { code: toSaveError(out.status) };
};

const run = async (
  tabId: number | undefined,
  c: Capture,
  extra: Extra,
): Promise<SaveState> => {
  const base = { url: c.url, at: Date.now() };
  await put(tabId, { phase: "saving", ...base });
  try {
    const r = await attempt(tabId, c, extra);
    if ("code" in r) return await put(tabId, { phase: "error", ...base, ...r });
    return await put(tabId, {
      phase: "saved",
      ...base,
      itemId: r.res.item.id,
      savedAt: r.res.item.saved_at,
      duplicate: r.res.duplicate,
      requeued: r.res.requeued,
      withAudio: r.withAudio,
    });
  } catch (error) {
    const code =
      error instanceof ServerError ? "server_unreachable" : "server_error";
    return put(tabId, { phase: "error", ...base, code });
  }
};

export const saveTab = async (
  tabId: number,
  c: Capture,
  extra: Extra,
): Promise<SaveState> => run(tabId, c, extra);

export const saveUrl = async (
  url: string,
  tabId?: number,
): Promise<SaveState> =>
  run(tabId, { url, isPost: true, restricted: true }, {});
