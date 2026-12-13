export const safeHref = (url: string | null | undefined): string | undefined =>
  url && /^https?:$/.test(URL.parse(url)?.protocol ?? "") ? url : undefined;
