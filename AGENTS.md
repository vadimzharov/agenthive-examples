# AGENTS.md

Instructions for coding agents working in this repository.

## Layout

Each example lives in its own directory. Today there's one: `guestbook/`
(Go 1.26, Redis). Work inside the example the issue is about.

## Before you open a PR (guestbook)

Run from `guestbook/`:

1. `make test`: gofmt, `go vet` and unit tests must pass. Add or update
   unit tests for every behavior you change.
2. `make e2e IMAGE_REPO=<registry>/<project>/guestbook`: builds and pushes
   the image, deploys it to your Kubernetes sandbox namespace
   (`$K8S_SANDBOX_NAMESPACE`) and runs `hack/e2e.sh`. It must end with
   `e2e: PASS`. If your change adds an API route or changes deployment
   behavior, extend `hack/e2e.sh` to cover it.
   The registry and project come from your task instructions. Never write
   a registry host name into this repository, a commit, or a PR.

Paste the last lines of both outputs into the PR's **Verified** section.

## Git and PRs

- Branch per issue: `issue-<n>-<short-description>`, off an up-to-date `main`.
- One PR per issue, titled in Conventional Commits form
  (`fix(guestbook): ...`, `feat(guestbook): ...`), body starting with
  `Closes #<n>`.
- Never merge a PR and never push to `main`: a human reviews and merges.
- Keep the change to what the issue asks. If the issue is unclear, say so
  in the PR (or in an issue comment if you can't make a sensible change)
  rather than guessing at a large redesign.
