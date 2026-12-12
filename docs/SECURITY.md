# <img src="../assets/icons/shield.svg" width="32" alt=""> Aqua Security Model

Aqua is a frontend for the host system's APT and dpkg tools. It does not replace the distribution's package trust model.

## What Aqua does

- Calls native package tools and preserves the dpkg package database.
- Delegates repository and package authentication to APT.
- Passes package arguments as process arguments rather than interpolating them into shell command strings.
- Requires interactive confirmation for package-changing operations.
- Shows an APT simulation before install, remove, purge, upgrade, full-upgrade, and autoremove operations.
- Refuses package mutations when standard input is not interactive.
- Sanitizes terminal control characters from package metadata before displaying it.
- Avoids writing a privileged process's theme changes into a caller-owned home directory.

## What Aqua does not do

- It does not sandbox package maintainer scripts. Installing packages can execute maintainer scripts with system privileges under the host package manager's normal behavior.
- It does not configure a Percent Linux or Aqua APT repository in version 0.6.1.
- It does not replace or manage APT signing keys.
- It does not provide a complete system security scanner.
- It does not provide rollback snapshots or guarantee recovery from a failed system upgrade.

## Understanding the checks

### `aqua security`

This is a focused review of selected APT configuration and source options related to unauthenticated or insecure repositories. It is not a complete audit of the host.

### `aqua verify`

This runs `dpkg --audit` and `dpkg --verify`. The latter is limited to checksums recorded by installed packages; it does not prove that the entire operating system is uncompromised.

### Release verification

The release's OpenPGP detached signature authenticates the SHA-256 manifest when verified against the maintainer's independently confirmed public-key fingerprint. The checksum manifest then verifies the downloaded release artifacts.

Never trust a public key solely because it is hosted beside the download. Confirm its full fingerprint through a separate trusted channel.

## Reporting security issues

For a security issue, avoid publishing credentials, tokens, private repository URLs, or sensitive logs in a public issue. Until the project publishes a dedicated private security contact, use the repository's [Security Advisories](https://github.com/irahax/Aqua/security/advisories) page when private reporting is available, or contact the maintainer through a verified channel.

Include a minimal reproduction, Aqua version, distribution, and architecture. Do not include private keys or passwords.
