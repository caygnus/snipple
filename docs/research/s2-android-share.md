# S2: what each app's share intent delivers (Android)

Ticket L4A-05, issue #118. **Status: provisional.** No phone or emulator was attached when this was written, so nothing below was captured on a device. Every row is "from docs / reports, not captured on device". Public documentation of these payloads barely exists, so many cells say "unverified" and give only the shape that sources imply. The owner confirms the real values with the probe (see "Capture on a phone"), then replaces the cells and the fixture files.

Searched 2026-12-14: Android developer docs, Chromium source, GitHub issues and PRs of apps that receive or rewrite shared links. Nothing was fetched from the apps themselves and no login or cookie was used.

## What each app sends

All seven are expected to arrive as `ACTION_SEND` with `type = text/plain` (the filter L4A-04a registers). "Confirmed in source" means read in published code or an issue; "unverified" means no source showed it.

| App | Version | Action / type | `EXTRA_TEXT` shape (anonymised) | `EXTRA_SUBJECT` | URL host | Tracking params | Post text included? | Evidence |
|---|---|---|---|---|---|---|---|---|
| Instagram (reel, photo post) | not captured | `SEND` `text/plain`, unverified | bare link `https://www.instagram.com/reel/<code>/?igsh=<token>` (photos: `/p/<code>/`) | unverified, expected none | `www.instagram.com`; a `/share/<token>` form is also reported | `igsh` | no (link only), unverified | `igsh` and the link shape: [igshare.me](https://igshare.me/blog/instagram-link-tracking-privacy-guide), [FattyURL](https://fattyurl.com/blog/shorten-instagram-link/) (vendor blogs, about Copy link and the share menu). `/share/` form: one reader comment on [TechIssuesToday](https://techissuestoday.com/instagram-reel-share-account-details/), unverified |
| TikTok | not captured | `SEND` `text/plain`, unverified | a short link `https://vm.tiktok.com/<code>/` (also `vt.tiktok.com`, `www.tiktok.com/t/<code>/`), possibly after a line of text such as the caption | unverified | `vm.tiktok.com`, `vt.tiktok.com`, `tiktok.com/t/` | none seen | unverified: [TSun PR #2](https://github.com/SaeedX302/TSun-TikTok-Downloader/pull/2) says its parser "extracts the URL from the full share message", which implies text around the link | Link shapes (no query string): [sparkle-suite PR #153](https://github.com/louis623/sparkle-suite/pull/153), [karakeep PR #3187](https://github.com/karakeep-app/karakeep/pull/3187). Short links carry no video id and need a redirect to resolve |
| YouTube (video, Short) | not captured | `SEND` `text/plain`, unverified | bare link `https://youtu.be/<id>?si=<token>`; Shorts `https://youtube.com/shorts/<id>?si=<token>`; `youtube.com/watch?v=<id>&si=<token>` also logged | unverified. Whether it holds the video title could not be confirmed | `youtu.be`, `youtube.com` | `si` (identifies the sharer) | no body text; title in subject is unverified | A received `https://youtube.com/watch?v=VIDEO_ID&si=TRACKING_ID` log line and the two forms listed: [android-youtube-shared](https://github.com/asilichenko/android-youtube-shared). `si`: [GrapheneOS #6481](https://github.com/GrapheneOS/os-issue-tracker/issues/6481) |
| LinkedIn | not captured | `SEND` `text/plain`, unverified | unverified. The spec expects a short link `https://lnkd.in/<code>`; a long form `https://www.linkedin.com/posts/<user>_<slug>-activity-<id>-<xxxx>` with `utm_source=share` and `utm_medium=member_android` is also plausible | unverified | `lnkd.in` expected | unverified | unverified | No source found. This row is the spec's expectation, not evidence |
| X | not captured | `SEND` `text/plain`, unverified | a post link `https://x.com/<user>/status/<id>`, with extra text possible | unverified | `x.com` (older: `twitter.com`) | unverified; `t=` and `s=` are commonly seen but no source shows them | unverified | [BetterXShare](https://github.com/Xposed-Modules-Repo/io.github.mathygamersyt.BetterXShare): the X app puts the shared text through `putExtra(String, CharSequence)`, and the module rewrites `https://x.com/i/status/<id>` inside it while keeping "the rest" of the text. `EXTRA_TEXT` may therefore be a `CharSequence`, not a `String` |
| Reddit | not captured | `SEND` `text/plain`, unverified | a share link `https://www.reddit.com/r/<sub>/s/<token>`; the app asks the server for it, and it redirects to `/r/<sub>/comments/<id>/<slug>/?share_id=...` | unverified | `www.reddit.com` (older `redd.it`) | `share_id` after the redirect; `utm_*` unverified | no body text; title in the slug only | [Morphe #1350](https://github.com/MorpheApp/morphe-patches/issues/1350), [Morphe PR #4948](https://github.com/MorpheApp/morphe-patches/pull/4948), [eddrit #351](https://github.com/corenting/eddrit/issues/351). They describe Copy link; one commenter says Share via adds the id too (screenshot only) |
| Chrome | not captured | `SEND` `text/plain` | the page URL (`getTextAndUrl()`; the source does not show whether page text is ever added) | the page title, set when it differs from the text | the page's own host | none added by Chrome | no | Chromium [`ShareHelper.getShareIntent`](https://chromium.googlesource.com/chromium/src/+/HEAD/components/browser_ui/share/android/java/src/org/chromium/components/browser_ui/share/ShareHelper.java): `EXTRA_SUBJECT = title` unless it equals the text, `EXTRA_TEXT = getTextAndUrl()`, `EXTRA_TITLE = title`. Android's [sharing guide](https://developer.android.com/training/sharing/send) says browsers share the current URL as text |

Facebook, Threads, Pinterest and other apps are not in the spec's seven and nothing was found for them. Add rows after capture if wanted.

## Changes

### (a) `EXTRA_SUBJECT` as `text` when `EXTRA_TEXT` is only a URL

Rule from the spec: adopt it only if it holds for both YouTube and Chrome.

- Chrome: the title is in `EXTRA_SUBJECT`, confirmed in source.
- YouTube: not confirmed by any source found.

**Provisional: do not adopt.** L4A-04a parses `EXTRA_TEXT` only, as written. Revisit only if the capture shows a title in `EXTRA_SUBJECT` for a YouTube video and a Short as well as for Chrome. If it does, the change is one line in `SharedText` (L4A-04a). Also check whether Reddit, X or LinkedIn put anything other than a title in the subject, since adopting would apply to them too.

### (b) Hosts no built-in adapter matches (for the Lane 2 owner, not fixed here)

Adapters in `server/pkg/sources` match: `instagram.com`, `linkedin.com`, `reddit.com`, `old.reddit.com`, `redd.it`, `tiktok.com`, `tiktokv.com`, `vm.tiktok.com`, `vt.tiktok.com`, `twitter.com`, `x.com`, `youtu.be`, `youtube.com`, `music.youtube.com`.

- `lnkd.in` matches none, so a LinkedIn short link lands as `web` until resolved (expected by the spec; whether the app sends it is unconfirmed).
- Hosts that match but are opaque tokens needing a redirect to resolve: TikTok `vm.tiktok.com`, `vt.tiktok.com` and `tiktok.com/t/<code>`; Reddit `/r/<sub>/s/<token>`; Instagram `/share/<token>`. Whether the server follows these redirects was not checked here.

Both go to the Lane 2 owner with the PR.

## Recommendation (provisional until captured on a device)

**Go on L4A-04a with the parse rule as specified** (first `https?://` match, trailing punctuation stripped, the rest as `text`, `EXTRA_SUBJECT` ignored). Reasons:

- Every source, and the Chromium code, puts the link in `EXTRA_TEXT`, so the parser reads the right field.
- At least TikTok may wrap the link in text, so the "rest as `text`" half of the rule matters and is already in it.
- The X app may send `EXTRA_TEXT` as a `CharSequence`. L4A-04a should read it with `getCharSequenceExtra(...)?.toString()`, not `getStringExtra`, or an X share could read as empty. The probe logs it that way.
- Nothing found argues for the `EXTRA_SUBJECT` change or against the `text/plain`-only filter.

The seven fixture files under `apps/android/app/src/test/resources/share/` hold the shapes in the table, anonymised, not captured strings. L4A-04a's `SharedTextTest.s2Fixtures` passing on them proves the parser handles these shapes, not that the apps send them. Replace each with the captured string.

## Capture on a phone

The probe is `SharePeekActivity` in the `debug` source set (label "S2 probe"). It logs the action, type, `EXTRA_TEXT`, `EXTRA_SUBJECT`, the `clipData` item count and the extras keys under the tag `S2Probe`, then closes at once. It saves nothing and sends nothing.

Logging the raw share is a deliberate exception to "logs carry no user content": S2 exists to record the real strings, the activity lives only in the `debug` source set (never in a release build), and it runs only on the owner's phone with public posts. Delete `SharePeekActivity`, its manifest entry and its label string once the table and fixtures hold the captured values.

1. Connect the phone with USB debugging on, and check `adb devices` lists it.
2. From the repo root, build and install the debug app: `cd apps/android && ./gradlew installDebug`.
3. Start the log: `adb logcat -c && adb logcat -s S2Probe`.
4. In each app below, open a **public** post, tap Share, and pick **S2 probe** in the share sheet (scroll the app row or tap "More" if it is not shown). One block prints per share:
   - Instagram: a reel and a photo post
   - TikTok: a video
   - YouTube: a video and a Short
   - LinkedIn: a post
   - X: a post
   - Reddit: a post
   - Chrome: any web page
5. Note each app's version (Settings, Apps, the app, App info).
6. Fill in the table above: version, `EXTRA_TEXT` shape with names, ids and tokens replaced by placeholders, `EXTRA_SUBJECT`, host, tracking params, whether the post's text is there. Replace the matching `s2_<app>.json` fixture with the anonymised `extra_text`, the `extra_subject` (or `null`), and the `url` and `text` the parser must return.
7. Remove "provisional" from the status line and the recommendation. Then close #118 and unblock L4A-04a.

Keep post links, usernames and tokens out of the commit: the `igsh`, `si`, `share_id` and `t` values identify the sharer.
