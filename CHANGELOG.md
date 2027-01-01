# Changelog

All notable changes to MANX are documented here (Keep a Changelog, semver from v0).

## [Unreleased]

### Development

- Test confirmation, dispatch counts and audit rows for every registered action
  with synthetic handlers. The gate tests no longer run host diagnostics or
  depend on the imaging action remaining a placeholder.

### Fixed

- The rescue menu now checks registry metadata with `manx --check-danger <action>`
  before running an action once. It stops on lookup failure, asks for confirmation
  only for destructive actions, and reports action and logging failures separately.

## [0.0.5] - 2026-12-28

### Security

- Require the Go 1.27.5 patch release for the net/http and net/http/internal/http2 security fixes (GO-2026-7052, GO-2026-7051, GO-2026-7049), and pin the govulncheck workflow to it.
- Require the Go 1.27.3 patch release for the crypto/x509 security fix (GO-2026-6809).

### Development

- Add a fail-closed ggshield commit-history gate before local pushes and PRs.
- Retire the local ggshield secret gate (`scripts/secret_gate.py`, `make secret-scan`,
  `make pre-push`) by owner decision on 2026-12-02.


- Require Go 1.27.2 to include the HTTP/TLS standard-library fixes identified by lifecycle CI.

### Fixed
- The release ISO now sets up the toolkit at boot. The published v0.0.3 and
  v0.0.4 release ISOs lacked `sysrescue.d/10-manx-autorun.yaml`, so `/toolkit`
  was never staged; only the bench variant had it, and only that was benched.
- The ISO's driver scripts now come from the release commit. Earlier builds
  reused copies staged in the build container.
- `manx-iso/build/pve-build-release.sh` replaces the per-version build scripts:
  it assembles both recipes from the release commit, compares every payload file
  read back from the finished ISO, and refuses to overwrite a version.
- Validate bench workflow inputs and pass them through environment variables so
  manual dispatch values cannot be evaluated as runner shell source.
- Download the Dell DSU bootstrap into a root-owned private temporary directory,
  validate the handoff file, and remove it after execution instead of reopening
  a predictable path in shared `/tmp`.

### Added
- Restricted `session` enrollment/diagnostic adapter shared by CLI, menu and TUI,
  with independent recovery keys, atomic offline journal and idempotent sync.
- `docs/runbooks/`: agent-first operating card + bootloop-triage ladder +
  Cove-restore-lane + qemu-guest disk-surgery walk-throughs — machine-structured
  (flat front-matter: title/triggers/first-verbs/spec), CI-locked: a runbook may
  only lead with verbs that exist in the registry (`TestRunbookFrontMatter`).
- Spec: `harness-up` added to the parity verb list (§10.3 bootstrap of an
  on-box agent harness; runner.choice pending operator decision).

### Changed
- Toolchain: `go.mod` directive bumped `go 1.24` → `go 1.27.1` (latest stable
  at time of writing; matches the codex-swarm patch-level pin convention).
  CI already tracked `go-version: stable`, so this aligns the pin with what
  CI was building all along.
- Indirect deps (govulncheck hygiene; all three are transitive via Bubble Tea):
  `golang.org/x/text` `v0.3.8` → `v0.42.0` and `golang.org/x/sys` `v0.30.0`
  → `v0.48.0`, clearing GO-2026-5970 and GO-2026-5024 — both were in
  uncalled code paths, so this is defence-in-depth rather than a fix.
  `golang.org/x/sync` followed to `v0.23.0` as a transitive requirement.
  `govulncheck ./...` now reports zero findings at every level.
- `make vulncheck` no longer swallows failures (`|| true` removed): the target
  now exits non-zero on a finding *or* on a missing `govulncheck` binary, so
  it reports honestly instead of printing success while running nothing.
  CI enforcement is unchanged — `govulncheck.yml` uses the action, not this
  target, and CONTRIBUTING already documents it as CI-enforced.

## [0.0.4] - 2026-10-04

### Added
- TUI polish: ASCII-cat header, **live status strip** (2 s ticker — UTC clock,
  host, kernel, uptime, toolkit, net, audit-row count), **rotating motd
  truths** (`t` bump), **audit-tail pane**, 5-line output viewport,
  alt-screen rendering.
- `docs/BENCH-REPORT-v0.0.4.md` (12/12 PASS).
- `docs/VENDOR-RESTORE-KIT.md`: Cove/N-able restore-kit manifest — public
  links where they exist, provenance where they don't (update-only installer
  is console-derived), versions + SHA256s; Rule Zero stated;
  licensed-test-device gap tracked internally, not as a public issue.

### Changed
- `actions.StatusSnapshot()` extracted as the single gatherer behind the
  `status` verb and the TUI strip — one implementation, three views.
- The net line prefers a non-loopback IPv4 interface (loopback is shown
  honestly if it is all there is).

## [0.0.3] - 2026-10-03

### Added
- `manx setup` verb: stages /toolkit from the boot media (idempotent; writes
  `/toolkit/.setup-complete`), with motd + PATH wiring — the in-Go twin of the
  ISO autorun script. Spec amended (PR #1157) to add `setup` + `detect-hw` to
  the function parity contract.
- First-boot auto-setup on the ISO: `sysrescue.d/10-manx-autorun.yaml` ships
  YAML-config `autorun.exec` entries (SystemRescue >= 9.05) for the setup
  script — restoring the kit at boot with zero keystrokes. Root cause of the
  old manual kick: name-based autorun only executes scripts whose names begin
  with `autorun`; `00-manx-setup.sh` was silently skipped.
- `sign-release` CI workflow: keyless (OIDC) cosign signing of `SHA256SUMS`
  on every published release, bundle uploaded as `SHA256SUMS.sigstore.json`
  (self-verified in-lane before upload).
- Bench recipe YAMLs canonicalized in-repo (`manx-iso/recipe/{base,bench}/`)
  so the CT build cycle no longer drifts from reviewable source.

### Changed
- `manx-tui`: Enter runs the selected verb through `GateRunner.RunView("tui", …)`
  with verb stdout captured into the viewport; destructive verbs show the
  §10.8 refusal plus the exact CLI command that can perform them. Fixed a verb
  mismatch (`collect-drivers` → `bootstrap-drivers`) and the garbled help line.

### Removed
- ~49 MB of committed raw `.ppm` screendumps (bench evidence kept as small
  `.png` only; `*.ppm` now gitignored).

## [0.0.2] - 2026-10-03

### Added
- Real verb implementations: `status` (live host/kernel/net/toolkit), `detect-hw`
  (lspci UNCLAIMED report to `/toolkit/out/drivers-report.txt`), `img-in`
  (lsblk/blkid inventory to `/toolkit/out/img-in-report.txt`).
- The motd: ASCII cat + incident-response truths + human truths at boot and on
  every new shell (`/etc/manx-motd`).
- GateRunner view contract across CLI/menu/TUI (audit rows tagged per view).
- `docs/BENCH-REPORT-v0.0.2.md`; hardening: shellcheck-clean overlay, CodeQL,
  SHA-pinned actions, `lint` lane (shellcheck + actionlint).

### Fixed
- Driver-leak bug in `detect-hw` parsing; POSIX shellcheck fixes across overlay.

## [0.0.1] - 2026-10-03

### Added
- bootstrap: spec, LICENSE (AGPL-3.0-or-later), SECURITY.md, CONTRIBUTING.md, AGENTS.md,
  CODEOWNERS, CI + govulncheck + dependabot, Makefile with codex-swarm-parity targets.
- CLI skeleton: `manx --list-actions` + `manx status` (one action surface, verb registry).
