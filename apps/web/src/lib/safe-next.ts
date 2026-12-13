const ORIGIN = "http://safe-next.invalid";

export const safeNext = (next: string | null): string => {
  if (!next?.startsWith("/")) return "/";
  let decoded: string;
  try {
    decoded = decodeURIComponent(next);
  } catch {
    return "/";
  }
  // The URL check catches what browsers strip before parsing, such as "/\t/host".
  return /^\/(?![/\\])/.test(decoded) &&
    URL.parse(next, ORIGIN)?.origin === ORIGIN
    ? next
    : "/";
};
