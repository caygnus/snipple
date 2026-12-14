# What the extension sends

The facts behind the store privacy answers and the policy page. The policy text
itself is C-08a.

## Sent when you save

Only when you click the toolbar button or "Save link to Snipple", the extension
sends this to your Snipple server:

- the page's URL (or the right-clicked link),
- its title and text,
- the page's description, site name and language,
- the author and the publish date,
- links to the post's media (video, audio, images),
- the note you typed, if any,
- the post's audio and one frame from the video, when the page lets the browser
  capture them.

## Sent when you sign in

The Google account email used to sign in, and the session that keeps you signed
in. The extension never sees your Google password.

## Not sent

- Nothing is read on pages you don't save. No script runs on a page until you
  ask to save it.
- No browsing history, tabs list or cookies are collected.
- Nothing is sold, used for ads, credit or lending, or shared with advertisers.
- People at Snipple don't read your saves, except to fix a problem you reported.

## Kept on your device

The sign-in session, the server address and the last save's status, in the
browser's extension storage.

## Store answers

| Store category                                                    | Covers                                                     |
| ----------------------------------------------------------------- | ---------------------------------------------------------- |
| Chrome: website content; Firefox: `websiteContent`                | the saved page's text, title, author, date and media links |
| Chrome: web history; Firefox: `browsingActivity`                  | the saved URL                                              |
| Chrome: authentication information; Firefox: `authenticationInfo` | the sign-in session                                        |
| Firefox: `personallyIdentifyingInfo`                              | the Google account email used to sign in                   |
