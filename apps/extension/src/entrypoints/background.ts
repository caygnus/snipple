import { handleMessage } from "../lib/handlers";
import type { Msg } from "../lib/messages";
import { saveUrl } from "../lib/save";

const SAVE_LINK = "save-link";

export default defineBackground(() => {
  browser.runtime.onMessage.addListener((m: Msg, _sender, sendResponse) => {
    handleMessage(m).then(sendResponse, () => sendResponse());
    return true;
  });

  browser.runtime.onInstalled.addListener(() => {
    browser.contextMenus.create({
      id: SAVE_LINK,
      title: "Save link to Snipple",
      contexts: ["link"],
    });
  });

  browser.contextMenus.onClicked.addListener((info, tab) => {
    if (info.menuItemId === SAVE_LINK && info.linkUrl) {
      saveUrl(info.linkUrl, tab?.id).catch(() => null);
    }
  });
});
