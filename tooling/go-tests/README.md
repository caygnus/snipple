# Go tests

Keeps Go tests on service and business logic. A test that calls no code under
test only asserts a constant, a default, a tag or a DTO's shape, which the
compiler, the validator and the OpenAPI contract already hold.

`check.go` parses every `_test.go` file under the current folder and fails a
`Test*` function whose body calls nothing but `t`'s methods, builtins and plain
std helpers (`fmt`, `strings`, `errors`, `reflect`, `slices`, `maps`, …).

## Use it

```sh
cd server && go run ../tooling/go-tests/check.go
```

- `server`'s `check-types` runs it after the comment check, so `bun run lint`
  and `bun run ci` fail on such a test.
- Bypass only for a real exception: put `//lint:static-test <reason>` on the
  line above the test. The reason is required.

## Decisions

- Test logic, not data. (owner, 2026-12-13)
- A heuristic on calls, not a coverage tool: it cannot tell a good test from a
  bad one, only a test that never runs the code. A test that calls a helper and
  then asserts a constant passes; review catches that. (agent, 2026-12-13)
