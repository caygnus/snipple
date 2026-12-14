# Tickets

`claim.ts` picks and claims tickets so two agents never build the same one.
A ticket is done when its GitHub issue (titled `<ID>: <title>`) is closed, and
claimed while the branch `ticket/<id>` exists on `origin`.

## Use it

```sh
bun tooling/tickets/claim.ts                  # tickets ready now, and the claimed ones
bun tooling/tickets/claim.ts L1-10            # claim one
bun tooling/tickets/claim.ts --release L1-10  # give it back
```

- **Ready:** the issue is open, no `ticket/<id>` branch exists, and every
  ticket in the spec's `waits_for` has a closed issue (`A-GATE` stands for the closed contract-freeze ticket).
- **Claim:** creates `ticket/<id>` at `main` through the GitHub API, which
  refuses (HTTP 422) when the ref already exists, so of two agents racing only
  one wins. It then comments on the issue.
- **After a claim:** build on `origin/main`, push with
  `git push origin HEAD:refs/heads/ticket/<id>`, and open the PR from that
  branch with `Closes #<issue>`. Merging closes the issue; deleting the
  branch on merge frees the name.

Needs `gh` signed in with write access to the repo.
