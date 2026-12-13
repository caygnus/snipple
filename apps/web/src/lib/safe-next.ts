import { base } from "#lib/base.ts";

const ORIGIN = "http://safe-next.invalid";

export const safeNext = (next: string | null): string => {
  if (!next?.startsWith(`${base}/`)) return `${base}/`;
  let decoded: string;
  try {
    decoded = decodeURIComponent(next);
  } catch {
    return `${base}/`;
  }
  // The URL check catches what browsers strip before parsing, such as "/\t/host".
  return /^\/(?![/\\])/.test(decoded) &&
    URL.parse(next, ORIGIN)?.origin === ORIGIN
    ? next
    : `${base}/`;
};
