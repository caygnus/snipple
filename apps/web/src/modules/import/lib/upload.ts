import type { components } from "@snipple/api-client";
import { ApiError, errorMessage } from "#lib/api-error.ts";

type Import = components["schemas"]["Import"];

export const MAX_IMPORT_BYTES = 104_857_600;
export const IMPORT_ACCEPT = ".zip,.json,.ndjson,.csv";
export const SAVED_POST_SCHEMA_URL =
  "https://github.com/omkar273/snipple/blob/main/api/schemas/saved-post.v1.json";

const POLLED = new Set<Import["status"]>(["uploaded", "parsing", "running"]);

export const importPollInterval = (i: Import | undefined): number | false =>
  i && POLLED.has(i.status) ? 2000 : false;

export const uploadErrorMessage = (
  status: number,
  body?: { code?: string; message?: string },
): string => {
  if (status === 413)
    return "That file is over 100 MB. Export only Saved (Instagram) or playlists (YouTube) and try again.";
  if (status === 415 && body?.code === "unsupported_file")
    return "Upload the .zip, .json, .ndjson or .csv file from your export.";
  if (status === 422 && body?.code === "unrecognised_export")
    return "We couldn't find saved posts in that file. Check it's an export from Instagram, TikTok, YouTube or LinkedIn, or a snipple.post.v1 file.";
  if (status === 429 && body?.code === "too_many_imports")
    return "You have 3 imports running. Wait for one to finish.";
  if (status === 0)
    return "Upload interrupted. Check your connection and try again.";
  return errorMessage(
    new ApiError(status, body?.code ?? "unknown", body?.message ?? ""),
  );
};

const parseBody = (text: string): { code?: string; message?: string } => {
  try {
    const body: unknown = JSON.parse(text);
    return typeof body === "object" && body !== null ? body : {};
  } catch {
    return {};
  }
};

export const uploadImport = async (o: {
  serverUrl: string;
  token: string;
  file: File;
  platform?: string;
  onProgress: (fraction: number) => void;
  xhr?: () => XMLHttpRequest;
}): Promise<Import> =>
  new Promise((resolve, reject) => {
    const xhr = o.xhr?.() ?? new XMLHttpRequest();
    const fail = (status: number, body?: { code?: string; message?: string }) =>
      reject(
        new ApiError(
          status,
          body?.code ?? "unknown",
          uploadErrorMessage(status, body),
        ),
      );
    const form = new FormData();
    form.append("file", o.file);
    if (o.platform) form.append("platform", o.platform);

    xhr.open("POST", `${o.serverUrl}/v1/imports`);
    xhr.setRequestHeader("Authorization", `Bearer ${o.token}`);
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) o.onProgress(e.loaded / e.total);
    };
    xhr.onerror = () => fail(0);
    xhr.onload = () => {
      const body = parseBody(xhr.responseText);
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- a 202 from createImport is an Import
      if (xhr.status === 202) resolve(body as Import);
      else fail(xhr.status, body);
    };
    xhr.send(form);
  });
