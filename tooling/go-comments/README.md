# Go comments

Keeps Go files free of comments, and fails a `//nolint` that does nothing.

`check.ts` reads every `.go` file under the current folder, except generated
ones (`// Code generated ... DO NOT EDIT.`), and fails on:

- **Any comment that is not a directive.** `//nolint:<linter> // <reason>`,
  `//go:...` and `//lint:...` stay. Text in strings does not count.
- **A `//nolint` for a linter that is off.** golangci-lint's `nolintlint`
  reports unused bypasses only for linters that run, so bypasses of a linter
  that is off pile up unseen. The enabled set comes from
  `golangci-lint linters`.

## Use it

```sh
cd server && bun ../tooling/go-comments/check.ts
```

`server`'s `check-types` runs it after golangci-lint, so `bun run ci` and the
pre-push hook fail on either one.
