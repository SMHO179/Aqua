# Compatibility Matrix

<p>
  <img alt="APT and dpkg target" src="https://img.shields.io/badge/PACKAGE_SYSTEM-APT%20%2B%20DPKG-2563EB?style=for-the-badge&logo=debian&logoColor=white">
  <img alt="Linux distributions" src="https://img.shields.io/badge/PLATFORM-GNU%2FLINUX-0F766E?style=for-the-badge&logo=linux&logoColor=white">
  <img alt="Current binary architecture" src="https://img.shields.io/badge/RELEASE_BINARY-AMD64-64748B?style=for-the-badge">
</p>

Aqua 0.6.1 is designed for Linux distributions that provide the APT package tools and dpkg database. It is not a cross-platform package manager.

## Distribution support

| Distribution | Recognition | Relationship to Aqua | 0.6.1 status |
|---|---|---|---|
| **Percent Linux (default)** | <img alt="Percent Linux" src="https://img.shields.io/badge/PERCENT_LINUX-DEFAULT-1D4ED8?style=for-the-badge&logo=linux&logoColor=white"> | Primary / first-party target | <img alt="Validation pending" src="https://img.shields.io/badge/PRIMARY_TARGET-VALIDATION_PENDING-2563EB?style=flat-square"> |
| **Debian 13 amd64** | <img alt="Debian" src="https://img.shields.io/badge/DEBIAN-LINUX-CE0058?style=for-the-badge&logo=debian&logoColor=white"> | Upstream base used in development | <img alt="Development environment validated" src="https://img.shields.io/badge/DEV_ENV-VALIDATED-15803D?style=flat-square"> |
| Ubuntu | <img alt="Ubuntu" src="https://img.shields.io/badge/UBUNTU-LINUX-E95420?style=for-the-badge&logo=ubuntu&logoColor=white"> | Debian-derived; APT + dpkg | <img alt="Expected compatible" src="https://img.shields.io/badge/EXPECTED_COMPATIBILITY-NOT_ALL_RELEASES_TESTED-D97706?style=flat-square"> |
| Linux Mint | <img alt="Linux Mint" src="https://img.shields.io/badge/LINUX_MINT-UBUNTU_BASED-86BE43?style=for-the-badge&logo=linuxmint&logoColor=white"> | Ubuntu- or Debian-based editions | <img alt="Expected compatible" src="https://img.shields.io/badge/EXPECTED_COMPATIBILITY-APT%20%2B%20DPKG-D97706?style=flat-square"> |
| Pop!_OS | <img alt="Pop!_OS" src="https://img.shields.io/badge/POP_OS-LINUX-48B9C7?style=for-the-badge&logo=popos&logoColor=white"> | Ubuntu-based | <img alt="Expected compatible" src="https://img.shields.io/badge/EXPECTED_COMPATIBILITY-NOT_CERTIFIED-D97706?style=flat-square"> |
| Kali Linux | <img alt="Kali Linux" src="https://img.shields.io/badge/KALI-SECURITY_LINUX-268BEE?style=for-the-badge&logo=kalilinux&logoColor=white"> | Debian-based | <img alt="Expected compatible" src="https://img.shields.io/badge/EXPECTED_COMPATIBILITY-NOT_CERTIFIED-D97706?style=flat-square"> |
| Raspberry Pi OS | <img alt="Raspberry Pi OS" src="https://img.shields.io/badge/RASPBERRY_PI_OS-LINUX-C51A4A?style=for-the-badge&logo=raspberrypi&logoColor=white"> | Debian-based | <img alt="Build for device architecture" src="https://img.shields.io/badge/SOURCE_BUILD-DEVICE_ARCHITECTURE-64748B?style=flat-square"> |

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

Aqua does not target systems whose native package managers are not APT/dpkg.

<p>
  <img alt="Fedora DNF not supported" src="https://img.shields.io/badge/FEDORA-DNF_NOT_SUPPORTED-3C6EB4?style=for-the-badge&logo=fedora&logoColor=white">
  <img alt="Arch Linux pacman not supported" src="https://img.shields.io/badge/ARCH_LINUX-PACMAN_NOT_SUPPORTED-1793D1?style=for-the-badge&logo=archlinux&logoColor=white">
  <img alt="Alpine Linux apk not supported" src="https://img.shields.io/badge/ALPINE-APK_NOT_SUPPORTED-0D597F?style=for-the-badge&logo=alpinelinux&logoColor=white">
  <img alt="NixOS Nix not supported" src="https://img.shields.io/badge/NIXOS-NIX_NOT_SUPPORTED-5277C3?style=for-the-badge&logo=nixos&logoColor=white">
</p>
<p>
  <img alt="Windows not supported" src="https://img.shields.io/badge/WINDOWS-NOT_SUPPORTED-0078D4?style=flat-square&logo=windows&logoColor=white">
  <img alt="macOS not supported" src="https://img.shields.io/badge/MACOS-NOT_SUPPORTED-555555?style=flat-square&logo=apple&logoColor=white">
  <img alt="BSD not supported" src="https://img.shields.io/badge/BSD-NOT_SUPPORTED-AB2B28?style=flat-square&logo=freebsd&logoColor=white">
</p>

This includes Fedora, RHEL, Rocky Linux, AlmaLinux, and openSUSE (RPM / zypper); Arch Linux and Manjaro (pacman); Alpine Linux (apk); NixOS (Nix); and Windows, macOS, and BSD systems.

Do not install Aqua on these systems by replacing, bypassing, or mixing their native package managers.

## Architecture notes

### Published 0.6.1 binary

The GitHub release publishes one Debian package:

| Asset | Debian architecture |
|---|---|
| `aqua-pm_0.6.1_amd64.deb` | <img alt="amd64" src="https://img.shields.io/badge/AMD64-x86__64-2563EB?style=flat-square"> |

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
