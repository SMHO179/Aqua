# Compatibility Matrix

Aqua 0.6.1 is designed for Linux distributions that provide the APT package tools and dpkg database. It is not a cross-platform package manager.

## Distribution support

| Distribution | Relationship to Aqua | 0.6.1 status |
|---|---|---|
| **Percent Linux (default)** | Primary / default target | Intended first-party target; validation on a published Percent Linux build is pending |
| **Debian 13 amd64** | Upstream base used in development | Development environment validated |
| Ubuntu | Debian-derived; APT + dpkg | Expected compatible; not individually certified |
| Linux Mint | Ubuntu- or Debian-based editions | Expected compatible when APT + dpkg are available |
| Pop!_OS | Ubuntu-based | Expected compatible; not individually certified |
| Kali Linux | Debian-based | Expected compatible; not individually certified |
| Raspberry Pi OS | Debian-based | APT/dpkg compatible; build for the device architecture |

“Expected compatible” means the distribution has the package-management interfaces Aqua uses. It does **not** mean every version, derivative, repository configuration, or hardware architecture has been tested.

## Required system tools

Aqua 0.6.1 relies on these native tools:

- `apt-get` — package operations and downloads
- `apt-cache` — package search and metadata
- `apt-mark` — hold and unhold package states
- `dpkg` — package database and integrity checks
- `sudo` — needed for privileged operations when Aqua is not already running as root

Aqua also reads standard APT source and configuration files. Run `aqua doctor` to see which required executables are present.

## Unsupported package ecosystems

Aqua does not target systems whose native package managers are not APT/dpkg. This includes, among others:

- Fedora, RHEL, Rocky Linux, AlmaLinux, and openSUSE (RPM / zypper ecosystems)
- Arch Linux and Manjaro (pacman)
- Alpine Linux (apk)
- NixOS (Nix)
- Windows, macOS, and BSD systems

Do not install Aqua on these systems by replacing, bypassing, or mixing their native package managers.

## Architecture notes

### Published 0.6.1 binary

The GitHub release publishes one Debian package:

| Asset | Debian architecture |
|---|---|
| `aqua-pm_0.6.1_amd64.deb` | `amd64` |

### Source packaging mappings

The source packaging script contains mappings for these Debian architecture names:

`amd64`, `arm64`, `armhf`, `armel`, `i386`, `ppc64el`, `ppc64`, `s390x`, `riscv64`, `loong64`, `mipsel`, and `mips64el`.

These are build-script mappings, not a promise that prebuilt binaries are published or that every target has passed device-level testing. The build host needs a compatible Go toolchain and packaging environment.

Check the local system:

```sh
dpkg --print-architecture
go version
aqua doctor
```

## Compatibility policy

A new distribution or architecture should be marked as tested only after a repeatable install, read-only command checks, simulated or controlled package operations, removal testing, and review of its APT source layout. Please include distribution version, architecture, and test results when proposing a compatibility update.
