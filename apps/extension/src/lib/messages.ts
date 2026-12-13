export interface Capture {
  url: string;
  isPost: boolean;
  platform?: string;
  externalId?: string;
  title?: string;
  kind?: string;
  text?: string;
  textPartial?: true;
  summary?: string;
  siteName?: string;
  language?: string;
  author?: { name?: string; handle?: string; url?: string };
  publishedAt?: string;
  thumbnailUrl?: string;
  media?: { kind: "video" | "audio" | "image"; url: string }[];
  frame?: string;
  restricted?: true;
}

export type SaveErrorCode =
  | "signed_out"
  | "rate_limited"
  | "rejected"
  | "unsupported_page"
  | "server_unreachable"
  | "server_error";

export type SaveState =
  | { phase: "saving"; url: string; at: number }
  | {
      phase: "saved";
      url: string;
      at: number;
      itemId: string;
      savedAt: string;
      duplicate: boolean;
      requeued: boolean;
      withAudio: boolean;
    }
  | { phase: "error"; url: string; at: number; code: SaveErrorCode };

export type Msg =
  | { type: "get-token" }
  | { type: "sign-in-google" }
  | { type: "sign-out" }
  | { type: "connect-server"; url?: string }
  | { type: "capture"; tabId: number }
  | {
      type: "save";
      tabId: number;
      capture: Capture;
      note?: string;
      collectionId?: string;
    };

export type ConnectReply =
  | { ok: true }
  | { ok: false; code: "invalid" | "insecure" | "unreachable" | "not_snipple" };

export type SignInReply =
  | { ok: true }
  | { ok: false; code: "cancelled" | "failed" };

export const send = async <T>(m: Msg): Promise<T> =>
  browser.runtime.sendMessage(m);
