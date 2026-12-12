# Instagram fetching at bulk scale (researched 2026-12-12)

Read-only research. No fetches were run against Instagram. Claims marked [UNVERIFIED] come from search snippets or memory, not a primary source I read.

## 1. yt-dlp without login
- Works intermittently for public reels. Issue 16402 (Mar 2026) shows a no-cookie `-F` listing succeeding (DASH audio + video). Metadata came from the web JSON API.
- Extractor (`yt_dlp/extractor/instagram.py`, read on master) maps `caption.text` to `description`, `user.full_name` to `uploader`, and `user.pk` or username to `uploader_id`. Title is "Video by <user>". Audio is a separate DASH m4a stream, so `-x` works for transcription.
- Photo-only posts and carousels: yt-dlp is a video tool. Issue 17077 (Jun 2026): image-only carousels fail with "No video formats found". A maintainer suggested `--write-thumb --ignore-no-formats-error` to get images and metadata. A contributor pointed to gallery-dl. Treat photo posts as "caption only, no audio".
- Block signatures, taken from the extractor source and issues:
  - `Instagram sent an empty media response. Check if this post is accessible in your browser without being logged-in...` Issue 17074 (Jun 2026) shows many users hitting it without cookies from one day. Adding cookies fixed it for some. Others still failed with cookies.
  - Login-redirect error: `You have exceeded the rate-limit for accessing posts anonymously`. This is a hard-coded message in the extractor, raised when the page redirects to /accounts/login.
  - "No csrf token set by Instagram API" appears as a warning even on successful runs.
- The extractor breaks often. Mid-2026 to Nov 2026 issues: 17074, 17124 and 17275 (404 with cookies), 17959 (HTML instead of JSON with cookies), 17918, 17903 and 17755 (stories with cookies), and 17683 (profile extraction). Several are closed after a fix, so pin to nightly and expect breakage.
- Issue 17070 ("Instagram banned IP") has no useful detail.
Confidence: high on fields and error text (primary source). Medium on how often anonymous access works (anecdotal).

## 2. Rate limits
- No official numbers exist. Neither yt-dlp nor instaloader gives a figure. I found no reliable public number for requests before a block, or for block length. Any number you see quoted elsewhere is folklore [UNVERIFIED].
- Instaloader troubleshooting page: it tracks its own request budget and, on a 429, waits until the "temporary ban is assumed to be expired" and retries. Cloud, VPN and proxy IPs get much stricter anonymous limits. Logged-in access "does not seem to be affected" by the IP type. It gives no block duration.
- yt-dlp issue 16402: a user rotated proxies and accounts and still hit the error "after a while".
- Anonymous limits are per IP and the first thing to trip. A home IP is the best case. Never run this from a cloud host.
Confidence: high that no official limits exist. Low on any figure.

## 3. Risk of the user's own cookies
- Documented: Instaloader says Instagram issues "checkpoint challenges" when it suspects automated login activity. The fix is to complete the challenge in a browser. It recommends reusing one long-lived session file instead of logging in repeatedly.
- yt-dlp issues show cookies are needed when anonymous access is blocked, and that cookie-authenticated requests can also fail (17275, 17959). I found no issue in yt-dlp's tracker reporting a ban from `--cookies-from-browser` on Instagram. My search found no documented case either way, so the ban rate is unknown. Absence of reports is not evidence of safety.
- Terms: I could not load Instagram's Terms page (it renders client-side). From memory, the Terms prohibit collecting data in an automated way without Meta's prior permission [UNVERIFIED, read it yourself at help.instagram.com/581066165581870]. Assume bulk scraping with an account violates them, so the account can be restricted or disabled at Meta's discretion.
- Honest summary: probable outcomes are a login challenge, a temporary "try again later" or action block, or forced re-login. A permanent ban is possible and unquantified. The cost falls on the user's real account, with their followers and DMs. Cookies also give the tool full account access, so they must never leave the machine.
Confidence: medium. The mechanism is documented, the frequency is not.

## 4. Lighter alternatives
- Official oEmbed (`graph.facebook.com/vNN/instagram_oembed?url=`): Meta's blog post of 2026-06-15 says it now works without an access token. It returns `version, provider_name, provider_url, html, width, type`. No caption field is listed, no author_name, no thumbnail. The docs say it is "only meant to be used for embedding" and bar other uses of its data. Limit: 1,000 requests/hour. Private, inactive and age-restricted accounts are unsupported. One search result claimed author_name and thumbnail were removed [UNVERIFIED]. Allowed, but the `html` blockquote may contain the caption text. That is unconfirmed, and using it for search likely breaks the embed-only rule. Treat it as gray.
- Public embed page (`/p/<code>/embed/captioned/`): a normal web page that includes caption and username in HTML. It is not an API. Parsing it is scraping, with no documented terms or limits, and it is probably rate-limited per IP like the other web endpoints [UNVERIFIED]. I did not fetch it.
- Official Graph API (Instagram Platform): it only exposes media owned by the authenticated business or creator account. It cannot read other people's saved posts. Not usable here.
- User's own data export (Settings > Accounts Center > Your information and activity > Download your information): it lists saved posts as links with timestamps, but no captions [UNVERIFIED on exact contents]. This is the sanctioned way to get the link list, and is the best way to build the import.
- Summary: allowed = the user's data export, the official oEmbed for embedding. Scraping = yt-dlp, the embed page, instaloader, gallery-dl.
Confidence: high on oEmbed fields and terms (primary). Low on the embed page.

## 5. Recommended strategy for ~500 links
1. Import links from the Instagram data export, not from scraping the saved page. Dedupe by shortcode. Store the link first so nothing is lost if fetching fails.
2. Make fetching a background queue, resumable, with per-link state (pending, ok, blocked, gone). Never block the UI.
3. Run the user's own machine, home IP, anonymous first. One request at a time, 20 to 45 s random delay (about 3 hours for 500), a longer 3 to 5 min break every 25 links. These numbers are my judgement, not documented limits.
4. Two passes: (a) metadata only (`yt-dlp --skip-download --dump-json`), saving caption and uploader, then make it searchable; (b) audio plus transcription (`-x`), done lazily and slowly, or only for reels the user opens or selects. Pass (a) delivers most of the search value cheaply.
5. On the first `empty media response` or login-redirect error: stop the whole queue, back off 30 min, then double (1h, 2h, 4h, cap 24h). Do not retry the same link more than 3 times. Do not auto-rotate proxies or accounts.
6. Cookies: off by default. Offer them as an explicit opt-in with a warning. Recommend a throwaway account, never the main one. Use the same low pace.
7. Tell the user: this takes hours to days; some posts will fail (deleted, private, photo-only); anonymous access can be cut off at any time; logging in has real account risk and may violate Instagram's Terms; their data stays local.
Confidence: medium. The design is sound, the specific delays are untested guesses.

## Sources
- https://github.com/yt-dlp/yt-dlp/blob/master/yt_dlp/extractor/instagram.py
- https://github.com/yt-dlp/yt-dlp/issues/16402
- https://github.com/yt-dlp/yt-dlp/issues/17074
- https://github.com/yt-dlp/yt-dlp/issues/17077
- https://github.com/yt-dlp/yt-dlp/issues/17070
- https://github.com/yt-dlp/yt-dlp/issues/17275
- https://github.com/yt-dlp/yt-dlp/issues/17959
- https://instaloader.github.io/troubleshooting.html
- https://developers.facebook.com/docs/instagram-platform/oembed
- https://developers.facebook.com/blog/post/2026/06/15/tokenless-access-to-meta-oembed-apis/
- https://help.instagram.com/581066165581870 (not loadable by my tool)
