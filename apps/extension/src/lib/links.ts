export const openExternal = (url: string): void => {
  try {
    const { protocol } = new URL(url);
    if (protocol === "http:" || protocol === "https:") {
      browser.tabs.create({ url }).catch(() => null);
    }
  } catch {
    // not a URL: nothing to open
  }
};
