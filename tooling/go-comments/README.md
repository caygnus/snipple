# Go comments

Keeps each Go comment to at most 2 lines, so a comment states the contract or
the why and nothing more.

golangci-lint has no linter that counts comment lines, so `check.ts` does. It
reads every `.go` file under the current folder and fails on a run of `//` lines
longer than 2. It skips text in raw strings. Directives such as `//go:embed` and
`//nolint:x`, and gofmt's blank `//` before them, do not count. It skips a file
with Go's `// Code generated ... DO NOT EDIT.` header, as golangci-lint does.

## Use it

```sh
cd server && bun ../tooling/go-comments/check.ts
```

- `server`'s `check-types` runs it after golangci-lint, so `bun run ci` and the
  pre-push hook fail on a long comment.
- Bypass only when the extra lines are extremely important, such as a wire
  format: put `//lint:long-comment <reason>` inside the comment. The reason is
  required. gofmt moves the directive to the end of a doc comment.
- What a comment may say is in
  [go-comments](../../.claude/rules/go-comments.md).

## Decisions

- A Go comment has at most 2 lines; a longer one needs a reason in the code.
  (founder, 2026-12-10)
- A Bun script, not a golangci-lint plugin: a module plugin needs a custom
  golangci-lint build in mise and CI. Comments are found line by line, so a
  `/* */` block comment is not counted. (agent, 2026-12-10)
