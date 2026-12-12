# Release and artifact verification

Aqua is distributed under the MIT License. The complete license text is in `LICENSE` and is installed as package copyright documentation.

## Build

```sh
./package-deb.sh
# Place the source ZIP beside the Debian package before signing.
GPG_KEY_ID="YOUR_KEY_FINGERPRINT" ./sign-release.sh
```

## Sign release artifacts with OpenPGP

A release signature must be created with the publisher's own private key. Never commit or upload a private key.

```sh
export GPG_KEY_ID="YOUR_PUBLIC_KEY_FINGERPRINT_OR_KEY_ID"
./sign-release.sh
```

This creates `SHA256SUMS.asc`. Publish the package, source ZIP, `SHA256SUMS`, and `SHA256SUMS.asc` together. Publish the corresponding public key or its fingerprint through a separate trusted channel, such as the project's verified repository.

Users can verify the signature and checksums with:

```sh
gpg --verify SHA256SUMS.asc SHA256SUMS
sha256sum --check SHA256SUMS
```

A valid checksum detects file changes only when the checksum manifest itself is trusted. The detached OpenPGP signature authenticates the manifest against the publisher's public key. Users should independently confirm the full key fingerprint before trusting it.

## GitHub release

Attach the `.deb`, source ZIP, `SHA256SUMS`, `SHA256SUMS.asc`, and public key to the GitHub Release. Never upload a private key.
