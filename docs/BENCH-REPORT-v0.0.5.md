# MANX v0.0.5 — bench acceptance report (pve-t340 VM 120, UEFI/OVMF)

Date: 2026-12-28. MTG-owned bench hardware only (Rule Zero).
Under test: main `c1a4d68`; binaries built from it with Go 1.27.5
(linux/amd64, `CGO_ENABLED=0`, `-trimpath`, `vcs.modified=false`).

| ISO | sha256 |
|---|---|
| `manx-iso-v0.0.5.iso` (release) | `67c8291b503b345cf6f2e179053d7d578132b85d12c2754051acd890cc4c93bd` |
| `manx-bench-iso-v0.0.5.iso` (bench variant) | `51383c1cb91d045136bd3bca80b8933f7b57afdb47a7fb5e294d658e35f5596f` |

## Release ISO

| Check | Verdict | Evidence |
|---|---|---|
| Payload read back from the ISO matches the release commit | PASS | 9 files, `pve-build-release.sh` |
| No bench SSH key, no `nofirewall`, no secret-shaped string | PASS | `pve-build-release.sh` |
| UEFI boot and toolkit setup with zero keystrokes | PASS | `v005-release-boot.png`, banner on serial at ~60 s |
| Control: v0.0.4 release ISO, same VM and steps | **FAILS** | `v005-control-v004-release-boot.png`: boots to a bare shell, toolkit not set up |

## Bench variant (same binaries and scripts, plus the SSH lane)

| Check | Verdict | Evidence |
|---|---|---|
| Payload read back from the ISO, and `MANIFEST.txt` on the guest | PASS | 11 files |
| `status`, `collect`, `detect-hw`, `setup` | PASS | exit clean, audit rows written |
| `img-out` without `--i-know` | PASS | refused, `denied` audit row |
| TUI: render, run `status`, refuse `img-out` | PASS | `v005-tui-status.png`, `v005-tui-refusal.png` |
| Dell driver lane uses a private directory | PASS | dir and file `0700 root`; symlink planted at the old `/tmp/bootstrap.cgi` ignored; directory removed |
| Driver script refuses non-root | PASS | exit 1 |

## Not covered

- The Dell lane ran with a stubbed download and a faked vendor string on a VM,
  not Dell's real bootstrap or Dell hardware.
- Legacy BIOS boot, Secure Boot and physical hardware were not booted.
- `session` was only checked to refuse without an endpoint. It is a lab feature
  with no supported service (#9).
