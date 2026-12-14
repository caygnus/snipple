import {
  AuthError,
  getAccessToken,
  signInWithGoogle,
  signOut,
  switchServer,
} from "./auth";
import type { ConnectReply, Msg, SignInReply } from "./messages";
import { captureTab, saveTab } from "./save";
import { ensureServer, ServerError } from "./server";

const connect = async (url?: string): Promise<ConnectReply> => {
  try {
    if (url === undefined) await ensureServer();
    else await switchServer(url);
    return { ok: true };
  } catch (error) {
    if (error instanceof ServerError) return { ok: false, code: error.code };
    throw error;
  }
};

const signIn = async (): Promise<SignInReply> => {
  try {
    await ensureServer();
    await signInWithGoogle();
    return { ok: true };
  } catch (error) {
    if (error instanceof AuthError) return { ok: false, code: error.code };
    if (error instanceof ServerError) return { ok: false, code: "failed" };
    throw error;
  }
};

const token = async (): Promise<string | null> => {
  try {
    await ensureServer();
  } catch (error) {
    if (error instanceof ServerError) return null;
    throw error;
  }
  return getAccessToken();
};

export const handleMessage = async (m: Msg): Promise<unknown> => {
  switch (m.type) {
    case "connect-server":
      return connect(m.url);
    case "get-token":
      return token();
    case "sign-in-google":
      return signIn();
    case "sign-out":
      await signOut();
      return { ok: true };
    case "capture":
      return captureTab(m.tabId);
    case "save":
      return saveTab(m.tabId, m.capture, {
        note: m.note,
        collectionId: m.collectionId,
      });
  }
};
