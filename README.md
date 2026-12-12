# Aqua Package Manager

Aqua is an independent, solo-developed package manager frontend for Debian-based GNU/Linux distributions, designed and developed by **IrahaX in Iran**.

Aqua uses the host system's APT and DPKG tools. It does not create a parallel package database, replace Debian packages, or disable APT repository authentication.

## Current version

**0.6.1** — source and Debian package reviewed and rebuilt for amd64.

The 0.6.1 codebase includes package operations, package and dependency inspection, repository diagnostics, transaction history, security configuration checks, terminal themes, shell completions, and a manual page.

## Build and test

Requirements: Go 1.22 or later, APT, DPKG, and Debian packaging tools.

```sh
go test ./...
go test -race ./...
go vet ./...
./package-deb.sh
```

The packaging script builds for the host's Debian architecture and runs tests and vet before creating the package.

## Install

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
```

Use a package built for your system architecture.

## Security model

- Package-changing operations require interactive confirmation and show an APT simulation.
- Aqua passes package names as process arguments rather than interpolating them into shell commands.
- Repository authentication and package signature verification remain the responsibility of APT.
- Aqua does not configure a third-party repository in this release.
- Aqua is not a sandbox for package maintainer scripts.

See [SECURITY.md](SECURITY.md) and [RELEASE.md](RELEASE.md).

## Mascot

**Munchy** is Aqua's mascot. The source bundle contains the original artwork at `assets/munchy.png`.

## License and attribution

Aqua source code is licensed under the MIT License; see [LICENSE](LICENSE). Third-party software, if added in future versions, remains under its own license.

Made with love by IrahaX for Percent Linux and Debian-based GNU/Linux distributions.
