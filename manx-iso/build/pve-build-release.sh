#!/usr/bin/env bash
# MANX release ISO build, run as root on the Proxmox host that owns the build CT.
# usage: pve-build-release.sh vX.Y.Z payload.tar
#
# payload.tar holds the repo's manx-iso/ tree at the release commit plus
# dist/manx and dist/manx-tui (see README.md). Both recipes are assembled from
# that payload alone: nothing staged in the CT by an earlier release is reused.
# Every payload file is then read back out of the finished ISO and compared.
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail

VER="${1:?usage: pve-build-release.sh vX.Y.Z payload.tar}"
PAYLOAD="${2:?usage: pve-build-release.sh vX.Y.Z payload.tar}"
CT="${MANX_BUILD_CT:-119}"
ISO_STORE="${MANX_ISO_STORE:-/var/lib/vz/template/iso}"

[[ "$VER" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "bad version: $VER" >&2; exit 2; }
for iso in "manx-iso-$VER.iso" "manx-bench-iso-$VER.iso"; do
  # published names are immutable; a fix means a new version
  [ ! -e "$ISO_STORE/$iso" ] || { echo "refusing to overwrite $ISO_STORE/$iso" >&2; exit 1; }
done

pct push "$CT" "$PAYLOAD" "/tmp/manx-$VER.tar"
pct exec "$CT" -- env VER="$VER" bash -s <<'IN_CT'
set -euo pipefail
ROOT=/opt/manx-build
REL="$ROOT/release-$VER"
[ ! -e "$REL" ] || { echo "refusing to reuse $REL" >&2; exit 1; }
mkdir -p "$REL/src"
tar -xf "/tmp/manx-$VER.tar" -C "$REL/src"
SRC="$REL/src/manx-iso"
OVL="$SRC/toolkit-overlay"

BASE="$ROOT/sysrescue-13.01-amd64.iso"
echo "$(sed -n 2p "$SRC/build/BASE-URL.sha256")  $BASE" | sha256sum -c -

assemble() { # $1 = base | bench
  local add="$REL/recipe-$1/iso_add" kit="$REL/recipe-$1/iso_add/manx/toolkit"
  mkdir -p "$kit/bin" "$kit/manx-iso-overlay" "$add/autorun"
  cp -r "$SRC/recipe/$1/iso_add/." "$add/"
  install -m 0755 "$REL/src/dist/manx" "$REL/src/dist/manx-tui" "$kit/bin/"
  install -m 0755 "$OVL"/bin/*.sh "$kit/manx-iso-overlay/"
  install -m 0644 "$OVL/MOTD.txt" "$OVL/README.ISO.md" "$kit/"
  install -m 0755 "$OVL/autorun/00-manx-setup.sh" "$add/autorun/"
  if [ "$1" = bench ]; then
    install -m 0755 "$SRC/build/bench/01-manx-bench-sshd.sh" "$add/autorun/00-manx-bench-sshd.sh"
  fi
  (cd "$add" && find . -type f ! -name MANIFEST.txt -exec sha256sum {} + | sort -k2) > "$REL/manifest-$1.txt"
  cp "$REL/manifest-$1.txt" "$add/manx/MANIFEST.txt"
}

build() { # $1 = base | bench, $2 = iso name
  local out="$REL/$2" back="$REL/readback-$1"
  bash "$ROOT/sysrescue-customize" --auto --source="$BASE" --dest="$out" \
    --recipe-dir="$REL/recipe-$1" --work-dir="$REL/work-$1" < /dev/null > "$REL/customize-$1.log" 2>&1 \
    || { tail -20 "$REL/customize-$1.log" >&2; return 1; }
  mkdir -p "$back"
  xorriso -osirrox on -indev "$out" -extract /manx "$back/manx" \
    -extract /autorun "$back/autorun" -extract /sysrescue.d "$back/sysrescue.d" < /dev/null > /dev/null 2>&1
  (cd "$back" && sha256sum --quiet -c "$REL/manifest-$1.txt")
  echo "$2: $(wc -l < "$REL/manifest-$1.txt") payload files match the release commit"
}

assemble base
assemble bench
# the release ISO must never carry the bench SSH lane
if grep -rlE 'ssh-(ed25519|rsa) |nofirewall: *true' "$REL/recipe-base"; then
  echo "bench-only content in the release recipe" >&2; exit 1
fi
build base "manx-iso-$VER.iso"
build bench "manx-bench-iso-$VER.iso"
if grep -aqE 'bfen_[0-9A-Za-z_-]{30,}|BEGIN [A-Z ]*PRIVATE KEY' "$REL/manx-iso-$VER.iso"; then
  echo "secret-shaped string found in the ISO" >&2; exit 1
fi
(cd "$REL" && sha256sum "manx-iso-$VER.iso" "manx-bench-iso-$VER.iso" > SHA256SUMS)
rm -rf "$REL/work-base" "$REL/work-bench" "/tmp/manx-$VER.tar"
IN_CT

for f in "manx-iso-$VER.iso" "manx-bench-iso-$VER.iso"; do
  pct pull "$CT" "/opt/manx-build/release-$VER/$f" "$ISO_STORE/$f"
done
pct pull "$CT" "/opt/manx-build/release-$VER/SHA256SUMS" "$ISO_STORE/SHA256SUMS-manx-$VER"
(cd "$ISO_STORE" && sha256sum -c "SHA256SUMS-manx-$VER")
echo "== $VER build finished =="
