# Release and artifact verification

Aqua is distributed under the MIT License. The complete license text is in [LICENSE](LICENSE) and is installed as package copyright documentation.

## Build the release artifacts

Run the build and signing commands from the extracted **clean-source ZIP**, where the Go source and packaging scripts are present. They are not in the current documentation-focused `main` branch.

~~~sh
./package-deb.sh
~~~

## Sign release artifacts with OpenPGP

Create the signature with the publisher's own private key. Never commit or upload a private key.

~~~sh
export GPG_KEY_ID="YOUR_PUBLIC_KEY_FINGERPRINT_OR_KEY_ID"
./sign-release.sh
~~~

The script creates a local file named `SHA256SUMS.asc`. Publish the Debian package, source ZIP, `SHA256SUMS`, detached signature, and public key together. Publish the public key or its full fingerprint through a separate trusted channel, such as the project's verified repository. The repository copy is available at [keys/aqua-public-key.asc](keys/aqua-public-key.asc).

## Verify a release

For the **0.6.1 GitHub release**, the uploaded signature asset is named `SHA256SUMS-1.asc`. Verify it using the exact downloaded filename:

~~~sh
gpg --verify SHA256SUMS-1.asc SHA256SUMS
sha256sum --check SHA256SUMS
~~~

The local signing script's canonical output name is `SHA256SUMS.asc`. For future releases, publish that canonical name once; avoid duplicate uploads that cause GitHub's asset name to gain a `-1` suffix.

A checksum detects file changes only when the checksum manifest itself is trusted. The detached OpenPGP signature authenticates the manifest against the publisher's public key. Users should independently confirm the full key fingerprint before trusting it.

## GitHub release checklist

Attach these public artifacts to the GitHub Release:

- The `.deb` package for each architecture actually built and tested.
- The clean source ZIP.
- `SHA256SUMS` and its detached `.asc` signature.
- `aqua-public-key.asc`.

Never upload a private key. Do not label an architecture as supported merely because a build-script mapping exists.
