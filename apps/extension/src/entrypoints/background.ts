import { handleMessage } from "../lib/handlers";
import type { Msg } from "../lib/messages";

export default defineBackground(() => {
  browser.runtime.onMessage.addListener((m: Msg, _sender, sendResponse) => {
    handleMessage(m).then(sendResponse, () => sendResponse());
    return true;
  });
});
