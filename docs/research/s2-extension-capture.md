# S2: what an MV3 extension can capture

Ticket L5-02 (issue #154), spike S2 for the browser extension. Run on 2026-12-14. **Provisional**: Chrome checks on public, signed-out pages are measured; everything that needs a login, Firefox, or a region the run could not reach is research or "not captured, needs owner run" (section 5 lists the steps). L5-04b, L5-04c and L5-05a may start from the table; L5-10 reruns the unmeasured rows on real saves.

## 1. What was and was not run

| Check | Status |
|---|---|
| Chrome 158 (headless, fresh profile, no cookies, no login), public pages, page context (same origin and CORS as a content script) | **measured**: YouTube, Instagram, LinkedIn |
| The built extension (`apps/extension/.output/chrome-mv3`, loaded through CDP `Extensions.loadUnpacked`), `scripting.executeScript` in the `ISOLATED` and `MAIN` worlds | **measured**, with a probe-only copy of the manifest that adds `host_permissions: <all_urls>` so no user gesture is needed (`activeTab` grants the same access on a click; the repo's manifest is untouched) |
| `executeScript` result size, Chrome | **measured**: 35,000,000 returned; so did 70,000,000, 134,217,728, 268,435,456 and 536,870,000 characters |
| TikTok | **not captured, needs owner run**: tiktok.com redirects this machine (India) to `/in/about`, a block page, so no post page loads here. Shape below is from `docs/research/post-shapes-instagram-tiktok-x.md` (yt-dlp), not observed |
| X | **not captured, needs owner run**: `x.com/<handle>/status/<id>` answered `ERR_HTTP_RESPONSE_CODE_FAILURE` to headless Chrome |
| Reddit | **not captured, needs owner run**: the page served a "Prove your humanity" challenge. Not bypassed |
| Anything signed in (all platforms), in-site navigation on Instagram, TikTok, LinkedIn | **not captured, needs owner run**. Signed out, an Instagram click opens a login dialog instead of navigating, and LinkedIn's second request in a row redirected to its sign-up wall |
| Firefox (all rows, `content.fetch`, the 35 MB result) | **not captured, needs owner run**: no Firefox on this machine. Section 4 gives what MDN documents |

No site was logged in to, no cookie or credential was used, no challenge was bypassed, and about ten pages were loaded in total. No real caption, handle or id is copied into the fixtures.

## 2. Table

`AB` = measured in Chrome signed out. `R` = research or yt-dlp notes, not observed. Fetch columns say whether `fetch(url)` run inside the page's origin returned a readable body.

| Platform | Post URL pattern (feed differs how) | Title / text / author / external id / published-time sources, most reliable first | Survives in-site navigation | Media URL source | Fetchable from page (Chrome / Firefox) | Frame capture | Audio verdict |
|---|---|---|---|---|---|---|---|
| Instagram `AB` | `/reel/<code>/`, `/p/<code>/`, `/<handle>/reel/<code>/`; home `/` and `/<handle>/` are feeds with many post links and no single post | **text**: embedded JSON `caption.text`, then `og:description`/`og:title` (decorated), then DOM. **author**: JSON `user.username`/`user.full_name`, DOM link `/<handle>/`. **id**: URL, JSON `code`. **time**: JSON `taken_at` (epoch s), `<time datetime>`. **thumbnail**: JSON `display_uri`, `og:image`. No title | JSON: **no** (hard load only; stale after navigation). `og:*`: no. URL and DOM: yes | `<video>` is `blob:` (MSE). Embedded JSON on a hard load carries `video_dash_manifest` (an audio-only `<AdaptationSet contentType="audio">` `BaseURL`, 441,614 bytes for a 66 s reel) and `video_versions[].url` (muxed mp4, 8,530,905 bytes) | **yes** / R: yes (`fbcdn.net` CDN answered 200 and 206 with a body, `credentials` omitted too; `Access-Control-Allow-Origin` is not readable from JS, the readable body proves it allows `instagram.com`) | `ok`: `blob:` video is not tainted | **hard load only** |
| TikTok `R` | `/@<handle>/video/<id>`, `/@<handle>/photo/<id>`, `vm.`/`vt.` short links; `/foryou` is the feed | **text**: rehydration JSON `itemStruct.desc`. **author**: `author.uniqueId`, `author.nickname`. **id**: URL, `itemStruct.id`. **time**: `createTime` (epoch s). Cover: `video.cover` | JSON: no (hard load only, hypothesis). DOM `data-e2e` selectors: yes | `<video>` `blob:` expected; JSON `video.playAddr` (mp4) and `music.playUrl` (audio) | **unknown**, needs owner run (yt-dlp needs cookies and headers for `playAddr`) | unknown (`blob:` expected, so `ok`) | `no` until the owner run proves a fetch; then `hard load only` |
| YouTube `AB` | `/watch?v=<id>`, `/shorts/<id>`, `youtu.be/<id>`; `/` is a grid, no player response | **title**: `document.title`, `ytd-watch-flexy` page title. **text**: description expander DOM; `ytInitialPlayerResponse.videoDetails.shortDescription` (hard load only). **author**: owner link `ytd-watch-metadata #owner a[href]` (`/@handle`), `videoDetails.author`. **id**: URL `v`, `ytd-watch-flexy[video-id]`, `#movie_player.getPlayerResponse().videoDetails.videoId`. **time**: `microformat.playerMicroformatRenderer.publishDate`, JSON-LD `uploadDate`. **thumbnail**: `https://i.ytimg.com/vi/<id>/maxresdefault.jpg` | **no for `og:*`, JSON-LD and `ytInitialPlayerResponse`**: after a click, they still described video A while URL, `document.title`, `ytd-watch-flexy[video-id]` and the owner link were video B. `#movie_player.getPlayerResponse()` is fresh | `blob:` (MSE). `streamingData.formats[0]` has only `signatureCipher`; the 26 `adaptiveFormats` have no `url` and no cipher (no direct audio URL anywhere) | **no**: no URL to fetch | `ok` (`blob:`) | **no** |
| LinkedIn `AB` | public `/posts/<slug>-activity-<id>-<hash>`; signed in `/feed/update/urn:li:activity:<id>/`; `/feed/` is the feed | **text**: `[data-test-id=main-feed-activity-card__commentary]`, then `og:description` and JSON-LD `description`. **author**: `[data-test-id=main-feed-activity-card__entity-lockup] a[href*="/in/"]` or `/company/` (strip `?trk=`). **id**: `article[data-activity-urn]` (and `data-attributed-urn` for `ugcPost`), URL. **time**: JSON-LD `datePublished`; DOM `<time>` is relative ("3d") only. **thumbnail**: `og:image`, `data-poster-url`. Title: none (the `og:title` is a decorated headline) | signed out: n/a (each post is its own load). Signed in: **unknown**; the DOM is a different SPA. JSON-LD exists only on the public page | `<video src="https://dms.licdn.com/…mp4">` with the same list in `data-sources` (640p and 720p, muxed mp4). 8,625,758 bytes for 55 s | **yes** / R: yes (200 with and without credentials and referrer) | **throws `SecurityError`** (https video without `crossorigin`: canvas tainted) | **yes** (muxed mp4, audio inside; the 25 MB cap, `LIMITS.audioBytes`, makes a video over about 3 min fall back to server fetch) |
| X `R` | `/<handle>/status/<id>`; `/home` | selectors only (fixtures): `article[data-testid=tweet]`, `[data-testid=tweetText]`, `[data-testid=User-Name] a[href]`, `time[datetime]`, status link for the id | unknown | `blob:` expected (HLS via MSE) | not tried | not tried | `no` |
| Reddit `R` | `/r/<sub>/comments/<id>/<slug>/`; `/r/<sub>/` | selectors only: `shreddit-post` attributes `post-title`, `author`, `permalink`, `created-timestamp`, `id="t3_<id>"`, `[slot=text-body]` | unknown | n/a | not tried | not tried | `no` |
| Web (`web`) | any other page | `og:*`, JSON-LD, `<time>` (L5-04a) | n/a | `<video>`/`<audio>` `src`, `og:video` | not tried | n/a | `no` |

Embedded JSON by platform, for `stale.html`: Instagram yes (`<script type="application/json" data-sjs>`, Relay payload), TikTok yes (`__UNIVERSAL_DATA_FOR_REHYDRATION__`, from yt-dlp), YouTube yes (`ytInitialPlayerResponse`, `ytInitialData`), LinkedIn **none** (JSON-LD only, and only on the public page), X none observed, Reddit none expected. So `stale.html` exists for instagram, tiktok and youtube; L5-04c skips its stale test.

## 3. Per-platform details

### Instagram (Chrome, signed out, measured)

- Reel page, hard load: 46 `script[type="application/json"][data-sjs]` blocks, one of about 620,000 characters of Relay data. The post is the object with `__typename: "XIGPolarisVideoMedia"`. Path: `xig_polaris_media.if_not_gated_logged_out`, with `code` (the shortcode, same as the URL), `pk`, `user.username`, `user.full_name`, `caption.text`, `taken_at`, `display_uri`, `video_versions[].url`, `video_dash_manifest` (an XML string), `has_audio`, `clips_metadata`.
- **Post id field**: `code`, found as `"code":"<shortcode>"` near `xig_polaris_media`. The extractor must read the `xig_polaris_media` whose `code` equals the URL's shortcode and drop it otherwise.
- The manifest's audio `<AdaptationSet contentType="audio">` has one `Representation` (`bandwidth` 52993) and a `<BaseURL>` (HTML-escaped `&amp;`) on `*.fbcdn.net`. `fetch` returned 200 for the whole file and 206 for a `Range` request, in the page, in `ISOLATED` and `MAIN` worlds of `executeScript`. A reel's audio is well under 25 MB; the muxed mp4 is not needed.
- Frame: `drawImage(video)` then `toDataURL` returned a frame (`blob:` source is same-origin).
- Hypothesis confirmed: reels play through MSE and the manifest with the audio-only file is in the JSON on a hard load. Not confirmed: the JSON after in-site navigation (signed in), which the plan treats as stale. A signed-out click only opens a login dialog.
- Signed out the page is wrapped in a login dialog (`[role=dialog]`) with a "Log in / Sign up" bar; the DOM still has `<time datetime>` (a list: the post first), the author link and the caption span.

### YouTube (Chrome, signed out, measured)

- Hard load: `og:*`, JSON-LD (`VideoObject`, two blocks), `ytInitialPlayerResponse`, `ytInitialData` (inline `var` scripts of 72 KB and 489 KB). `<video>` is `blob:`; `drawImage` works.
- **Post id field**: `ytInitialPlayerResponse.videoDetails.videoId`.
- **Stale hazard confirmed** (Review Focus 1): after clicking a related video, `window.ytInitialPlayerResponse.videoDetails.videoId`, `og:url`, `og:title` and the JSON-LD `name` still held the first video, while `location.href`, `document.title`, `ytd-watch-flexy[video-id]`, the owner link and `#movie_player.getPlayerResponse()` held the second. Read the second set, and drop the first unless its id equals the URL's `v`.
- Media: `streamingData.formats` had one entry with only `signatureCipher`; all 26 `adaptiveFormats` had neither `url` nor `signatureCipher`. No audio URL exists to fetch. Hypothesis confirmed (verdict `no`; the server's yt-dlp fetch covers audio). `/` (feed) has no player response, no JSON-LD and `og:type=website`.

### LinkedIn (Chrome, signed out, measured)

- Public post `/posts/<slug>-activity-<id>-<hash>`: JSON-LD `VideoObject` (`datePublished`, `description`, `contentUrl`, `thumbnailUrl`); `article[data-activity-urn]`; author link in `[data-test-id=main-feed-activity-card__entity-lockup]`; commentary in `p[data-test-id=main-feed-activity-card__commentary]`.
- `<video>` has an `https://dms.licdn.com/playlist/vid/v2/…/mp4-640p-30fp-crf28/…` `src` and `data-sources` (JSON array of `{src,type}` for 640p and 720p), `data-digitalmedia-asset-urn`. The `src` is a muxed mp4 with audio. `fetch` returned the whole 8,625,758 bytes (200); `credentials: omit` and `referrerPolicy: no-referrer` too. Hypothesis (mp4 sources in a data attribute) confirmed.
- `drawImage` threw `SecurityError`: the https video has no `crossorigin` attribute, so the canvas is tainted. `captureFrame` returns `undefined` (it catches). Frames are `no` for LinkedIn; the thumbnail still comes from `og:image`.
- **Not observed**: the signed-in DOM (`/feed/update/…`), the feed, in-site navigation.

### TikTok, X, Reddit

Not reachable or not allowed in this run. TikTok's shape (`__UNIVERSAL_DATA_FOR_REHYDRATION__` → `__DEFAULT_SCOPE__["webapp.video-detail"].itemInfo.itemStruct.{id, desc, createTime, author.{uniqueId, nickname}, video.{playAddr, downloadAddr, cover}, music.playUrl}`, statusCode `10216/10222/10204` for private or blocked) comes from yt-dlp, summarised in `docs/research/post-shapes-instagram-tiktok-x.md` §2. The `data-e2e` selectors in the fixtures are community-documented and unverified. The X and Reddit selectors are likewise from public knowledge.

## 4. MV3 limits (research; Firefox and signed-in rows rest on these)

- Content-script and `executeScript` fetches obey the **page's** CORS rules, not the extension's, in Chrome from 73 and in Firefox from 101 on Manifest V3: [Changes to Cross-Origin Requests in Chrome Extension Content Scripts](https://www.chromium.org/Home/chromium-security/extension-content-script-fetches/); MDN [Content scripts](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Content_scripts) ("content scripts are subject to the same CORS policy as the page they are running within"). So a CDN that allows `www.instagram.com` allows the injected function, and one that does not, fails. This matches the measured `ISOLATED` and `MAIN` results.
- **`content.fetch` does not exist in Firefox MV3**: MDN, same page: "content.XMLHttpRequest and content.fetch() are not available" in Manifest V3. The spike's Step 2 "try both" therefore likely resolves to plain `fetch`; L5-04a's `fetchMedia` falls back to it when `content.fetch` is absent, which is correct either way. *Owner run to confirm.*
- `activeTab` grants temporary host access to the current tab after a user gesture (toolbar click, context menu, command); `executeScript` and `insertCSS` then work without `host_permissions`. It lapses on navigation or tab close. Pages the extension may never script: `chrome://`, the Chrome Web Store, `about:`, the PDF viewer, other extensions' pages ([chrome.scripting](https://developer.chrome.com/docs/extensions/reference/api/scripting), [Content scripts](https://developer.chrome.com/docs/extensions/develop/concepts/content-scripts)). Measured: without a grant, `executeScript` fails with "Cannot access contents of the page".
- `executeScript` runs in the `ISOLATED` world by default: it sees the DOM and `<script>` text but **not** page globals such as `window.ytInitialPlayerResponse` (a `MAIN` world function sees them but runs in the page's context, and the page can tamper with it). L5-04b's YouTube reader must therefore parse the inline `<script>` text, use `world: 'MAIN'`, or stay on the DOM. Measured: both worlds fetched the Instagram and LinkedIn media.
- The page's CSP does not apply to a function passed as `func`; it limits only page scripts. Shadow DOM: `querySelector` does not cross closed roots; The elements the fixtures use were found with plain `querySelector` on YouTube, Instagram and LinkedIn (measured); Reddit's `shreddit-*` components and X are not measured, so a reader must fall back to `og:*` rather than fail if a selector sits in a shadow root. SPA navigation fires no extension event without `webNavigation`/`tabs` (not in the manifest); a save is a click, so the reader runs after the navigation, and the stale-JSON rule is the only defence.
- `scripting.executeScript` results go through extension messaging. **Measured in Chrome 158: a string of 536,870,000 characters returned.** The limit that matters is V8's string length, far above 35,000,000. **Firefox: not measured**; Firefox structured-clones results between processes and is believed to accept large strings, but that needs the owner run.

## 5. Owner run (what is left, with exact steps)

Needed to turn "provisional" into "measured". Use your own logged-in browsers; never share the cookies.

1. Build and load: `cd apps/extension && bun install && bunx wxt build && bunx wxt build -b firefox`. Chrome: `chrome://extensions` → Developer mode → Load unpacked → `apps/extension/.output/chrome-mv3`. Firefox 140+: `about:debugging#/runtime/this-firefox` → Load Temporary Add-on → `apps/extension/.output/firefox-mv3/manifest.json`.
2. For each site in the list below, in Chrome signed out (private window), Chrome signed in, and Firefox signed out: open the post URL **by typing it** (hard load) and again **by clicking from the feed** (in-site navigation). Paste the probe (section 7) into the page's DevTools console and copy the JSON. Sites: TikTok (one video, one photo post, one from `/foryou`), Instagram (reel, photo `/p/`, one from the home feed), YouTube (video, one from `/`), LinkedIn (video post, text post, one from `/feed/`), X (`/<handle>/status/<id>`), Reddit (a text post). Use public posts that you do not mind opening.
3. TikTok needs a network where tiktok.com loads. If the media fetch returns a body, set `tiktok` to `hard load only` (or `yes` if it also works after in-site navigation) in the block below.
4. In the extension's service worker console (Chrome: `chrome://extensions` → Snipple → "service worker"; Firefox: `about:debugging` → Inspect), with a normal tab active, click the toolbar icon once (grants `activeTab`), then run `chrome.tabs.query({active:true,currentWindow:true}).then(([t])=>chrome.scripting.executeScript({target:{tabId:t.id},func:()=>'a'.repeat(35_000_000)})).then(r=>r[0].result.length)` (`browser.` in Firefox). If it fails in Firefox, halve and bisect, and put the largest length that returns in `MAX_SCRIPT_RESULT_CHARS`.
5. In Firefox, from the same console, on an Instagram or LinkedIn tab, run the `fetch` and `content.fetch` check (section 7, "Firefox fetch") and record which works.

## 6. Verdict (provisional)

- **Go** for in-page audio capture on **LinkedIn** (`yes`: muxed mp4 on a public https `src`, measured) and **Instagram** (`hard load only`: audio-only DASH file from embedded JSON, measured). Both fall back to server fetch when the body is over `LIMITS.audioBytes` or the JSON is stale.
- **No-go** for YouTube (no fetchable URL; measured) and, until the owner run, TikTok, X, Reddit and generic pages. Their saves send the URL, text and media hints, and the server fetches.
- Frames: Instagram and YouTube return a frame; LinkedIn's tainted canvas means none.
- Findings for the next tickets: (a) read YouTube from the DOM, not from `og:*` or the player response, after navigation; (b) Instagram's JSON must match the URL shortcode; (c) `content.fetch` is likely absent on Firefox MV3, so `fetchMedia`'s fallback is the real path; (d) a YouTube reader that needs page globals must use `world: 'MAIN'`.

## 7. Probes

Console probe, run on a post page (what produced section 2; read-only, fetches only the page's own media with `Range` headers):

```js
(async () => {
  const o = { url: location.href, title: document.title };
  o.og = Object.fromEntries([...document.querySelectorAll('meta[property^="og:"],meta[name="description"]')].map((m) => [m.getAttribute("property") || m.getAttribute("name"), m.content.slice(0, 80)]));
  o.jsonld = [...document.querySelectorAll('script[type="application/ld+json"]')].map((s) => { try { const j = JSON.parse(s.textContent); return Object.keys(Array.isArray(j) ? j[0] : j).join(","); } catch { return "bad"; } });
  o.jsonScripts = [...document.querySelectorAll('script[type="application/json"]')].map((s) => ({ id: s.id, len: s.textContent.length }));
  o.globals = ["ytInitialData", "ytInitialPlayerResponse", "__UNIVERSAL_DATA_FOR_REHYDRATION__", "SIGI_STATE", "__NEXT_DATA__"].filter((k) => k in window);
  o.videos = [];
  for (const v of document.querySelectorAll("video")) {
    const s = v.currentSrc || v.src, r = { kind: s.split(":")[0], dataSources: v.getAttribute("data-sources")?.slice(0, 160), rs: v.readyState };
    try { const c = document.createElement("canvas"); c.width = c.height = 32; c.getContext("2d").drawImage(v, 0, 0, 32, 32); c.toDataURL("image/jpeg"); r.frame = "ok"; } catch (e) { r.frame = "throws " + e.name; }
    if (/^https?:/.test(s)) { try { const f = await fetch(s, { headers: { Range: "bytes=0-1023" } }); r.fetch = { status: f.status, type: f.headers.get("content-type") }; } catch (e) { r.fetch = "throws " + e.message; } }
    o.videos.push(r);
  }
  console.log(JSON.stringify(o, null, 1));
})();
```

Firefox fetch (service worker console, tab active after a toolbar click; replace `URL` with a media URL from the probe):

```js
browser.tabs.query({ active: true, currentWindow: true }).then(([t]) =>
  browser.scripting.executeScript({ target: { tabId: t.id }, args: ["URL"], func: async (u) => {
    const out = { contentFetch: typeof content !== "undefined" && typeof content.fetch };
    for (const [name, f] of [["fetch", fetch], ["content.fetch", globalThis.content?.fetch]]) {
      try { const r = await f(u, { headers: { Range: "bytes=0-1023" } }); out[name] = r.status; } catch (e) { out[name] = "throws " + e.message; }
    }
    return out;
  } })).then((r) => console.log(r[0].result));
```

## 8. Fixtures

`apps/extension/src/extract/fixtures/<platform>/{post.html,feed.html}` for all six, and `stale.html` for instagram, tiktok and youtube. Line 1 is `<!-- url: … -->`; line 2 says whether the structure was observed or taken from notes. Instagram, YouTube and LinkedIn `post.html` (and YouTube's `stale.html`) copy the structure seen in section 3 with invented text; TikTok, X, Reddit and every `feed.html` (signed-out feeds were login walls or empty grids) are **unverified** structure (the owner run should correct them before L5-04b and L5-04c lean on them).

## 9. For L5-05a

Provisional: `tiktok` is `no` because no TikTok page loaded and nothing was fetched; `MAX_SCRIPT_RESULT_CHARS` is Chrome's measured pass at 35,000,000 (Chrome accepted up to 536,870,000) and Firefox is unmeasured. CDN origins to revisit after v1 (host permissions), where the server fetch is the only path today: `*.googlevideo.com` (YouTube), TikTok CDNs (`*.tiktokcdn.com`, `*.tiktok.com`), `*.fbcdn.net` and `scontent.cdninstagram.com` (Instagram, if a signed-in fetch fails), `dms.licdn.com` (LinkedIn, if a signed-in fetch fails).

```ts
export const AUDIO_VERDICT = { instagram: 'hard load only', tiktok: 'no', youtube: 'no', linkedin: 'yes', x: 'no', reddit: 'no', web: 'no' } as const;
export const MAX_SCRIPT_RESULT_CHARS = 35000000; // smaller of Chrome and Firefox, Step 3
```
