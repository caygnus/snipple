# Chrome Web Store listing

Pasted into the Developer Dashboard at C-08c. Copy stays in the voice in
`docs/brand/voice.md`.

## Name

Snipple

## Summary

Save the post or page you're on to Snipple, then find it later by what you
remember.

## Description

You saved it because it mattered. A recipe, a café, a workout, a money tip you
meant to try. Then it sank into a Saved tab, one of a dozen across your apps.

Snipple keeps what you save from any app and finds it again from whatever you
remember, the way you'd ask a friend: "the guy explaining index funds" or "that
pasta place near the station".

This extension saves from your browser:

- Click the Snipple button on a post, video or page to save it.
- Right-click any link and choose "Save link to Snipple".
- It reads the page only at the moment you save. Nothing is read on pages you
  don't save.

Snipple notes what was said in a video, not just the caption, so you can find it
from a line you remember.

You sign in with Google. Your saves are private to you, and the same library
shows up in the Snipple Android app, on the web and in Telegram.

Snipple is open source (github.com/omkar273/snipple), made by Caygnus, an
independent studio in Bengaluru.

Saving is easy. Finding is Snipple.

## Category

Productivity

## Language

English

## Single purpose

Save the post or page in the current tab, or a right-clicked link, to the user's
Snipple library so they can find it later.

## Permission justifications

| Permission     | Why                                                                                               |
| -------------- | ------------------------------------------------------------------------------------------------- |
| `activeTab`    | Reads the post the user is looking at, only after they click the toolbar button or the menu item. |
| `scripting`    | Runs the page reader in that tab at that moment; no script runs on any page otherwise.            |
| `storage`      | Keeps the sign-in session, the server address and the last save's status.                         |
| `identity`     | Opens Google sign-in in a browser window.                                                         |
| `contextMenus` | Adds "Save link to Snipple" to the right-click menu on links.                                     |

The extension requests no host permissions and no optional host permissions.

## Remote code

No. All code ships in the package; the extension loads no script from the
network.

## Privacy practices tab

Data collected:

- Website content: the saved page's text, title, author, date and media links.
- Web history: only the URL the user saves.
- Authentication information: the sign-in session.

Used only to provide the save. Not sold, not used for ads, credit or lending,
and not read by people except to fix a problem the user reported.

Certify all three limited-use statements.

Privacy policy URL: `https://<web-host>/app/privacy` (the web app's page; the
owner fills the host at C-08a).

What is sent, in full: [privacy.md](privacy.md).

## Reviewer notes

Owner step at C-08c: enter a test Google account for the reviewer in the
dashboard's test instructions field. Never commit it.

Steps to give the reviewer: sign in with the test account from the popup, open
any public post or article, click the Snipple button, and see "Saved" with a
link to the library.

## Images

The 1280×800 screenshots and promo tiles come from L5-10. The 128 px icon is
`src/public/icon/128.png`.
