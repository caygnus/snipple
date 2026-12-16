# Go services

Keeps every service in one shape, so its name, constructor and file can be
guessed (decision 69).

`check.go` parses the non-test files under `internal/service` and fails when:

- **An exported struct has exported methods.** Make it private and expose an
  interface. Job workers, which have a `Work` method, are exempt because River
  calls them.
- **A `xService` struct has no `NewXService`** that returns its interface.
- **A package has more than one `...Service` struct.** Merge them, or make the
  extra one a private helper.

`forbidigo` in `server/.golangci.yaml` bans `fx.In`, so a constructor lists its
dependencies as arguments.

## Use it

```sh
cd server && go run ../tooling/go-services/check.go
```

`server`'s `check-types` runs it, so `bun run lint` and `bun run ci` fail on a
service in another shape. There is no bypass; add one when a real exception
appears.
