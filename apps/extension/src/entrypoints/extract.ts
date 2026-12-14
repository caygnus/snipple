import { captureFrame } from "../extract/frame";
import { extract } from "../extract/index";

export default defineUnlistedScript(() => {
  const c = extract(document, new URL(location.href));
  if (c.isPost && c.platform) {
    const f = captureFrame(document);
    if (f) c.frame = f;
  }
  return c;
});
