# Firefox Add-ons listing

Pasted into addons.mozilla.org at C-08c. Copy stays in the voice in
`docs/brand/voice.md`.

## Name

Snipple

## Summary

Save the post or page you're on to Snipple, then find it later by what you
remember: a line someone said, a place, roughly when you saved it. Right-click
any link to save it too. Private to you.

## Description

The same as `chrome.md`'s description. Keep the two identical.

## Categories

Bookmarks, Productivity (AMO lets you pick two).

## Add-on ID

`snipple@snipple.extension`, set in `wxt.config.ts`. Minimum Firefox 140.

## Data collection

The store build declares, in
`browser_specific_settings.gecko.data_collection_permissions.required`:
`authenticationInfo` (the sign-in session), `browsingActivity` (the saved URL),
`personallyIdentifyingInfo` (the Google account email used to sign in) and
`websiteContent` (the saved page's text). What is sent:
[privacy.md](privacy.md).

Privacy policy URL: `https://<web-host>/app/privacy`.

## Reviewer notes

Paste this into "Notes to reviewer".

```text
Snipple saves the page or link the user clicks to the user's Snipple library. It reads a page only after the user clicks the toolbar button or the "Save link to Snipple" menu item, and sends it to the Snipple server named at build time. It requests no host permissions and loads no remote code.

Test account: enter it in the AMO form at C-08c. It is never in the repository.

Build steps (Node 24 and bun, pinned in mise.toml at the repo root; the source zip holds everything needed):

1. Unzip the sources zip and run `mise install`, or install the versions in mise.toml.
2. Run `bun install --frozen-lockfile`.
3. Run `cd apps/extension && SNIPPLE_STORE_BUILD=1 WXT_DEFAULT_SERVER_URL=<server url given in the submission form> bun run zip`.
4. The built package is apps/extension/.output/snipple-<version>-firefox.zip. Its contents match the submitted package.

The code is Svelte 5 and TypeScript, built by WXT (Vite). Entry points are in apps/extension/src/entrypoints.
```

## Images

The 1280×800 screenshots come from L5-10.
