# Contributing to Snipple

By taking part you agree to the [code of conduct](CODE_OF_CONDUCT.md).

| Where | Best for |
|---|---|
| [Issues](https://github.com/omkar273/snipple/issues) | Bugs, ideas, and telling us which app you save from most |
| [docs/tickets/](docs/tickets/README.md) | The board: every piece of work, what it waits for, and when it's done |
| [docs/brand/](docs/brand/README.md) | Voice, palette, type, logo and components; every screen follows it |
| [deploy/README.md](deploy/README.md) | How the hosted service is deployed, rolled back and run, and how to self-host |

## What's where

```text
server/                the Go server: cmd/snipple, internal/, pkg/
apps/                  android, web, extension
packages/              the API client and UI shared by web and extension
api/openapi.yaml       the REST contract
deploy/                Dockerfiles, the Compose file for self-hosting, and the operator guide (deploy/README.md)
config/deploy.yml      Kamal config for the hosted service
docs/product.md        what we build and why
docs/architecture.md   the source of truth, with a numbered decision log
docs/roadmap.md        the build order
docs/plans/            lane overviews the tickets link to
docs/tickets/          one folder per ticket: spec.md, plan.md
docs/brand/            the brand book
docs/research/         the evidence behind the decisions
savebench/             the research prototype (Python Telegram bot), see its README
bench/                 the search benchmark, see its README
tests/                 prototype tests: uv run pytest
```

## How we work

Pick a ticket whose dependencies are merged and claim it with `bun tooling/tickets/claim.ts <ID>`, so nobody else builds it. Set up with `mise install && bun install`; each ticket's "done when" command is its check, and `bun run ci` runs every check locally. Add tests only when a maintainer asks, finish when the "done when" check passes, and open your pull request ready for review with `Closes #<issue>`. If a plan and the architecture disagree, the architecture wins. Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) (`feat(android): add the share toast`). Two rules never bend: no social-media logins, and secrets never go in git. [AGENTS.md](AGENTS.md) has the full guide, written for coding agents and just as useful for people.

## Good first pieces

- A `snipple.post.v1` transformer, in any language, that brings in saves from an app we don't cover yet ([how](docs/architecture.md#platform-neutral-data-layer)).
- Once you know the codebase, a Go adapter in `server/pkg/sources`.
- Public posts you saved, with from-memory queries for the benchmark ([protocol](bench/PROTOCOL.md)).

## License

[AGPL-3.0](LICENSE). Use it, change it and share it freely; if you run a modified version as a service, you have to publish your changes under the same license. If that doesn't work for your company, open an issue and we can talk about a commercial license.
