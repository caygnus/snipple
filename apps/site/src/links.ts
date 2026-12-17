export const links = {
  appUrl: "/app",
  privacy: "/app/privacy",
  deleteAccount: "/app/delete-account",
  playStore: undefined as string | undefined,
  chromeExtension: undefined as string | undefined,
  firefoxExtension: undefined as string | undefined,
  github: "https://github.com/omkar273/snipple",
  license: "https://www.gnu.org/licenses/agpl-3.0.html",
  studio: "https://caygnus.com",
};
export const start = links.playStore
  ? { label: "Get the app", href: links.playStore }
  : { label: "Start free", href: links.appUrl };
export const benchProtocol = `${links.github}/blob/main/bench/PROTOCOL.md`;
export const connectorGuide = `${links.github}#bring-your-saves-to-claude-and-chatgpt`;
