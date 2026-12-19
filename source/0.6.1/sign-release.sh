#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
KEY_ID=${GPG_KEY_ID:-}
if [ -z "$KEY_ID" ]; then
  echo "Set GPG_KEY_ID to your OpenPGP key fingerprint or key ID." >&2
  exit 2
fi

set --
for artifact in "$ROOT"/aqua-pm_*.deb "$ROOT"/aqua-pm-*-source.zip; do
  [ -f "$artifact" ] || continue
  set -- "$@" "$(basename "$artifact")"
done
if [ "$#" -eq 0 ]; then
  echo "No release artifacts found. Build the package and place the source ZIP beside it." >&2
  exit 1
fi

cd "$ROOT"
sha256sum "$@" > SHA256SUMS
gpg --armor --detach-sign --local-user "$KEY_ID" --output SHA256SUMS.asc SHA256SUMS
gpg --verify SHA256SUMS.asc SHA256SUMS
printf '\nSigned release manifest: %s\n' "$ROOT/SHA256SUMS.asc"
