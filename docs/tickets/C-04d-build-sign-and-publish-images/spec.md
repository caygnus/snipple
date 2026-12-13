---
id: C-04d
title: "Build, sign and publish images"
lane: phase-c-integrate-ship
size_h: 1.0
waits_for: [C-02]
blocks: [C-04a]
features: []
split_from: C-04a
---

# C-04d: Build, sign and publish images

## Why

Every environment must run exactly the bytes that were built and tested, so images are built once per commit, signed, and passed on by digest (decision 62). Building them in parallel keeps the pipeline short. Owner: the integration owner.

## What it must do

- `.github/workflows/deploy.yml` starts here. It runs on `workflow_run` of the CI workflow (`types: [completed]`, `branches: [main]`), only when `conclusion == 'success'`, `head_branch == 'main'` and `event == 'push'`.
- Job `build`: a matrix over `server` (`deploy/server.Dockerfile`), `fetcher` (`deploy/fetcher.Dockerfile`, `--target final`) and `egress-proxy` (`deploy/egress-proxy`), all in parallel:
  - `docker/setup-qemu-action` and `docker/setup-buildx-action`; build `linux/amd64,linux/arm64` (D58);
  - layer cache in the registry (`type=registry,ref=ghcr.io/omkar273/snipple-<name>:buildcache,mode=max`);
  - push only the immutable tag `:<head_sha>`, and record the pushed digest;
  - sign the digest with keyless cosign, and attach build provenance with `actions/attest-build-provenance`.
- The job's outputs are the three digests (`ghcr.io/omkar273/snipple-<name>@sha256:…`), which C-04a's jobs consume.
- Permissions per job: `contents: read`, `packages: write`, `id-token: write`, `attestations: write`; nothing at workflow level. Every action pinned by SHA (zizmor checks this).

## Gives

- The `build` job of `.github/workflows/deploy.yml` and its digest outputs.
- Signed, attested, multi-arch images in GHCR for every green `main` commit.

## Uses

- The Dockerfiles from A-10 and L2-05; CI from A-11; D58.

## Out of scope

- Migrating and deploying the digests, and rollback: C-04a.

## Done when

- A push to `main` with green CI runs `build` green, with the three matrix legs in parallel.
- `docker buildx imagetools inspect ghcr.io/omkar273/snipple-server:<sha>` (and `snipple-fetcher`, `snipple-egress-proxy`) lists `linux/amd64` and `linux/arm64`.
- `cosign verify ghcr.io/omkar273/snipple-server@<digest> --certificate-identity-regexp 'https://github.com/omkar273/snipple/.*' --certificate-oidc-issuer https://token.actions.githubusercontent.com` passes, and `gh attestation verify oci://ghcr.io/omkar273/snipple-server@<digest> -R omkar273/snipple` passes.

## Read first

- `docs/architecture.md`: Deployment; decision 62
- `docs/plans/README.md`: D58
- [C-04a spec](../C-04a-deploy-job-and-production-settings/spec.md)
