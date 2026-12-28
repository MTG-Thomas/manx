# manx-iso/build: remaster inputs

This directory is the *build contract* for the Linux ISO remaster
(the inputs the CI container consumes; see `docs/BUILD-PIPELINE.md`).

- `BASE-URL.sha256` — two lines: (1) the pinned SystemRescue ISO URL, (2) its
  sha256, matching the sha the cache key hashes. CI refuses to remaster from an
  upstream whose hash drifts.
- `build-remaster.sh` — the one script that turns (base ISO + `toolkit-overlay/`
  + `dist/bin/*`) into `out.iso`. Containerized in the CI lane; no human steps.

Long-term these merge into a `Dockerfile` (digest-pinned) behind a `deps.lock`
(apt version pinning) — until then the honest claim is "reproducible inputs,
verified manifest" (see the pipeline doc §Reproducibility).

## Release build (the lane that ships)

`iso-linux.yml` has never produced an ISO; releases are built on the MTG Proxmox
host with `pve-build-release.sh`. From a clean checkout of the release commit:

```sh
mkdir -p payload/dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o payload/dist/ ./cmd/manx ./cmd/manx-tui
git archive HEAD manx-iso | tar -x -C payload
tar -C payload -cf payload.tar manx-iso dist
# copy payload.tar and pve-build-release.sh to the host, then there:
bash pve-build-release.sh vX.Y.Z payload.tar
```

Bench **both** ISOs before publishing. Do not reuse `pve-v003-build.sh` or
`manx-ct-build.sh`: they are the v0.0.1-v0.0.3 records and leave the driver
scripts at whatever an earlier release staged.
