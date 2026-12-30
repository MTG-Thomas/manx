# Repository guidance for AI agents working on MANX.

This repo is deliberately written to be both human- and agent-navigable.

## What this repo is

`github.com/MTG-Thomas/manx` implements the **MANX** rescue toolkit.
The authoritative design lives in `MTG-Thomas/bifrost-workspace-legacy`:
[`docs/rescue/MANX-SPEC.md`](https://github.com/MTG-Thomas/bifrost-workspace-legacy/blob/135db93af94e12148ae46cb9ace7bceb2456afef/docs/rescue/MANX-SPEC.md)
(that repository is archived). Read that spec first for any design question; do not
duplicate its content here.

## Non-negotiables for agent work

- AGPL-3.0-or-later — `SPDX-License-Identifier: AGPL-3.0-or-later` header on new
  source files.
- ONE action surface, THREE views. Every new capability added here must be:
  - a single verb under `internal/actions/` (one implementation),
  - surfaced via `cmd/manx` (CLI),
  - exposed in the `whiptail` menu (`manx-iso/toolkit-overlay/bin/rescue-menu.sh`),
  - exposed in `manx-tui` (Bubble Tea view of the same surface),
  - ordered by the audit contract: every destructive verb writes an audit row to
    `internal/audit`, and every row is identical no matter which view invoked it.
- No `panic` outside `main()`. Destructive verbs require an explicit `--i-know`
  confirmation in every view.
- No secrets in artifacts. Never bake meshes keys/credentials into the ISO,
  manx-tui strings, or the audit log. CI runs a secret-shape scan before release.
- Correctness over cleverness: `make check` (gofmt/vet/test) plus
  `-race` in CI (see codex-swarm's CI as the maturity reference).

## Conventions

- `Makefile` targets follow `MTG-Thomas/codex-swarm`: `all/check/build/test/vet/fmt/fmt-check/vulncheck/check/clean`.
- `CHANGELOG.md` is Keep-a-Changelog (Always update on PRs that change behavior).
- Prefer `testify` over hand-rolled asserts; match codex-swarm's CI shape.
- Cross-repo references resolve to `bifrost-workspace-legacy` docs via absolute URLs.

## Where the "what" lives

- SPEC: authority (`bifrost-workspace-legacy/docs/rescue/MANX-SPEC.md`)
- CLI: `cmd/manx/main.go`, operations in `internal/actions/*.go`
- TUI: `cmd/manx-tui/main.go` (Bubble Tea), view-only, same verbs
- ISO overlay scripts: `manx-iso/toolkit-overlay/bin/*` (whiptail + shell)
- Audit/state/self: `internal/{audit,state}/*.go`

## Secret protection

The local ggshield secret gate was retired on 2026-12-02 by owner decision;
secret protection now relies on GitHub secret scanning with push protection,
the GitGuardian GitHub App's pull-request check (not a required check), branch
protection and review, and CI has no repository secret scan beyond the release
workflow's secret-shape scan of the built ISO. Agents must still never commit
credentials.
