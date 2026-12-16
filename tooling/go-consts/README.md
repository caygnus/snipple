# Go typed constants

Keeps a closed set of string values a type. A group of constants such as
`"queued"`, `"ready"` and `"failed"` written as plain untyped strings lets a
status be passed where a kind is expected, and the compiler says nothing. A
named type (`type Status string`, `StatusReady Status = "ready"`) makes that a
compile error.

`check.go` parses every non-test `.go` file under the current folder and fails
a `const` block that holds two or more untyped string constants whose names
start with the same word (`statusReady`, `statusFailed`) and whose values look
like tokens (letters, digits and `_ . : / -`, at most 40 characters, no
spaces). Generated code (`dbgen`), migrations and `testdata` are skipped.

## Use it

```sh
cd server && go run ../tooling/go-consts/check.go
```

- `server`'s `check-types` runs it after the Go test check, so `bun run lint`
  and `bun run ci` fail on a new untyped group.
- Fix it with a named type and typed constants. Convert to a plain string only
  where a framework forces it (a database row, `river.JobArgs.Kind() string`).
- Bypass only when the values are not one closed set (header names, file names,
  map keys): put `//lint:untyped-const <reason>` on the line above `const`. The
  reason is required.
- `baseline.txt` lists the groups that existed when the rule was added, one
  `path:FirstConstName` per line. A group on the list passes; a group fixed
  later prints a note to remove its line. Never add a line for new code.
- `check.go --print-baseline` prints the current groups in that format.

## Decisions

- Types over literals for closed sets. (owner, 2026-12-16)
- A heuristic on names and values, not a type analysis: two constants sharing a
  leading word and holding token-like strings are treated as one set. It can
  flag a group that is not a set (use the bypass) and miss one that is spread
  over several `const` blocks. (agent, 2026-12-16)
- A baseline instead of fixing every group at once: converting job kinds,
  statuses and depths touches the database and River's `Kind() string`, so each
  conversion is its own change. (agent, 2026-12-16)
