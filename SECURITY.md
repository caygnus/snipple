# Security policy

## Report a vulnerability

Use GitHub's private reporting: open the repository's **Security** tab and
choose **Report a vulnerability**. Please don't open a public issue or pull
request for a security problem.

Include what you found, how to reproduce it, and the version or commit. We
acknowledge a report within 3 working days and tell you when it's fixed.

## Scope

Snipple is pre-release. Fixes land on `main`; there are no maintained older
versions yet. In scope: the server, the web app, the browser extension, the
Android app, the Telegram bot, the MCP server and the self-host Compose files.

Never test against other people's accounts or data. A finding that needs a
user's social-media login, cookie or password to reproduce is out of scope,
because Snipple never asks for one.
