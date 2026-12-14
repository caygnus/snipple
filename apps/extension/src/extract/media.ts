type MediaResult =
  | { base64: string; type: string }
  | { error: "too_large" | "failed" };

// Self-contained: executeScript({ func }) sends only this function's source, so it imports nothing.
export const fetchMedia = async (
  url: string,
  maxBytes: number,
): Promise<MediaResult> => {
  try {
    // oxlint-disable-next-line typescript/no-unsafe-assignment -- Firefox-only global, absent from the DOM types
    const content: { fetch?: typeof fetch } | undefined = Reflect.get(
      globalThis,
      "content",
    );
    const res = content?.fetch ? await content.fetch(url) : await fetch(url);
    if (!res.ok || !res.body) return { error: "failed" };
    const reader = res.body.getReader();
    const chunks: Uint8Array[] = [];
    let size = 0;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      size += value.length;
      if (size > maxBytes) {
        await reader.cancel();
        return { error: "too_large" };
      }
      chunks.push(value);
    }
    let binary = "";
    for (const chunk of chunks) {
      for (let i = 0; i < chunk.length; i += 0x8000) {
        binary += String.fromCharCode(...chunk.subarray(i, i + 0x8000));
      }
    }
    return {
      base64: btoa(binary),
      type: res.headers.get("content-type") ?? "",
    };
  } catch {
    return { error: "failed" };
  }
};
