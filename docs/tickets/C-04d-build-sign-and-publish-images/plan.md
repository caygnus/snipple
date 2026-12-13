# C-04d: Build, sign and publish images Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the three images once per green `main` commit, in parallel, multi-arch, signed and attested, and hand their digests to the deploy jobs.

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md).

---

### C-04d: Build, sign and publish images

Split from C-04a · Depends on: C-02 · Blocks: C-04a · Size: 1 h · Owner: integration owner

**Files:** Create: `.github/workflows/deploy.yml` (the `build` job only; C-04a adds the rest). Modify: `deploy/README.md` (add "Images").

- [ ] **Step 1: Trigger.** `on: workflow_run: {workflows: [<the name: of .github/workflows/ci.yml>], types: [completed], branches: [main]}`, `permissions: {}` at workflow level, `concurrency: {group: deploy-build-${{ github.event.workflow_run.head_sha }}, cancel-in-progress: false}`.
- [ ] **Step 2: `build` job.** `if:` the three conditions from the spec. `strategy.matrix.image: [{name: server, file: deploy/server.Dockerfile, context: ., target: ""}, {name: fetcher, file: deploy/fetcher.Dockerfile, context: ., target: final}, {name: egress-proxy, file: deploy/egress-proxy/Dockerfile, context: deploy/egress-proxy, target: ""}]`. Permissions: `contents: read`, `packages: write`, `id-token: write`, `attestations: write`. Steps:
  1. `actions/checkout` at `github.event.workflow_run.head_sha`, `persist-credentials: false`.
  2. `docker/login-action` to `ghcr.io` with `GITHUB_TOKEN`.
  3. `docker/setup-qemu-action`, `docker/setup-buildx-action`.
  4. `docker/build-push-action` with `platforms: linux/amd64,linux/arm64`, `tags: ghcr.io/omkar273/snipple-${{ matrix.image.name }}:${{ github.event.workflow_run.head_sha }}`, `cache-from`/`cache-to` `type=registry,ref=…:buildcache,mode=max`, `provenance: false` (the attestation below replaces it), `push: true`. Keep its `digest` output.
  5. `sigstore/cosign-installer`, then `cosign sign --yes ghcr.io/omkar273/snipple-<name>@<digest>`.
  6. `actions/attest-build-provenance` with `subject-name: ghcr.io/omkar273/snipple-<name>`, `subject-digest: <digest>`, `push-to-registry: true`.
- [ ] **Step 3: Outputs.** A matrix can't name outputs per leg, so each leg uploads `digest-<name>.txt` as an artifact; a small `digests` job (`needs: build`) downloads them and sets `outputs.server`, `outputs.fetcher`, `outputs.egress_proxy` to the full `image@sha256:…` references. C-04a's jobs read `needs.digests.outputs.*`.
- [ ] **Step 4: Runbook.** `deploy/README.md` "Images": where they are, how to verify a signature (`cosign verify …`) and an attestation (`gh attestation verify …`), and that each package is set public once.

**Done when:** the spec's "Done when" holds.
