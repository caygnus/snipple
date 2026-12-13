import { unwrap } from "./api-error";
import type { Runtime } from "./runtime";

export type ExportFormat = "json" | "csv";

const pad = (n: number): string => String(n).padStart(2, "0");

export const exportFilename = (
  contentDisposition: string | null,
  format: ExportFormat,
  today: Date,
): string => {
  const named = /filename="?([^";]+)"?/i.exec(contentDisposition ?? "")?.[1];
  if (named && !/[/\\]/.test(named)) return named;
  const date = `${today.getFullYear()}-${pad(today.getMonth() + 1)}-${pad(today.getDate())}`;
  return `snipple-export-${date}.${format}`;
};

export const fetchExport = async (
  rt: Runtime,
  format: ExportFormat,
): Promise<{ blob: Blob; filename: string }> => {
  const result = await rt.api.GET("/v1/export", {
    params: { query: { format } },
    parseAs: "blob",
  });
  const blob = await unwrap(Promise.resolve(result));
  return {
    blob,
    filename: exportFilename(
      result.response.headers.get("Content-Disposition"),
      format,
      new Date(),
    ),
  };
};

export const saveBlob = (blob: Blob, filename: string): void => {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
};

export const downloadExport = async (
  rt: Runtime,
  format: ExportFormat,
): Promise<void> => {
  const { blob, filename } = await fetchExport(rt, format);
  saveBlob(blob, filename);
};
