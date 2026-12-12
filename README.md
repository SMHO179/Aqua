<!-- Aqua Package Manager | Maintained by IrahaX for Percent Linux -->

<p align="center">
  <img src="assets/munchy.webp" alt="Munchy, the Aqua mascot, peeking out of a cardboard box" width="250">
</p>

<h1 align="center">Aqua Package Manager</h1>

<p align="center">
  <strong>A friendlier command line for APT.</strong><br>
  A polished, cat-powered frontend for Debian-family GNU/Linux systems.
</p>

<p align="center">
  <img alt="Latest release" src="https://img.shields.io/github/v/release/irahax/Aqua?display_name=tag&style=for-the-badge&color=2563eb">
  <img alt="MIT License" src="https://img.shields.io/github/license/irahax/Aqua?style=for-the-badge&color=16a34a">
  <img alt="Go 1.22 or later" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white">
  <img alt="APT and dpkg" src="https://img.shields.io/badge/Package_System-APT%20%2B%20dpkg-2563EB?style=for-the-badge&logo=debian&logoColor=white">
</p>
<p align="center">
  <a href="https://github.com/irahax/Aqua/issues"><img alt="Open issues" src="https://img.shields.io/github/issues/irahax/Aqua?style=flat-square&logo=github"></a>
  <a href="https://github.com/irahax/Aqua/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/irahax/Aqua?style=flat-square&logo=github"></a>
  <a href="https://github.com/irahax/Aqua/releases"><img alt="Release downloads" src="https://img.shields.io/github/downloads/irahax/Aqua/total?style=flat-square&logo=github"></a>
  <a href="docs/README.md"><img alt="Project wiki" src="https://img.shields.io/badge/PROJECT_WIKI-OPEN-0F766E?style=flat-square&logo=gitbook&logoColor=white"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#supported-systems">Supported systems</a> ·
  <a href="#command-center">Command center</a> ·
  <a href="docs/README.md">Wiki & documentation</a> ·
  <a href="#security-first">Security</a>
</p>

---

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/info-circle.svg" width="19" height="19" alt=""> What is Aqua?

**Aqua** is an independent package-management frontend created by **IrahaX** for **Percent Linux**. It brings a colorful terminal experience, useful package tools, diagnostics, and the Munchy mascot to systems that use APT and dpkg.

Aqua works with the package manager already on your system. It keeps native Debian packages, APT repositories, dependency resolution, repository authentication, and the dpkg database. It does **not** create a second package database or replace APT.

> **The idea:** make everyday package management feel clearer and more welcoming — without hiding what the system is doing.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/stars.svg" width="19" height="19" alt=""> Highlights

| Area | Capability |
|---|---|
| <img alt="Package tools" src="https://img.shields.io/badge/PACKAGES-AVAILABLE-2563EB?style=flat-square&logo=debian&logoColor=white"> | Install, remove, purge, download, search, inspect, hold, and unhold packages |
| <img alt="System maintenance" src="https://img.shields.io/badge/MAINTENANCE-TOOLS-0F766E?style=flat-square&logo=linux&logoColor=white"> | Refresh indexes, upgrade packages, clean caches, and check dependencies |
| <img alt="Diagnostics" src="https://img.shields.io/badge/DIAGNOSTICS-READY-7C3AED?style=flat-square&logo=gnometerminal&logoColor=white"> | Inspect repositories, check package integrity, review selected APT trust settings, and run system checks |
| <img alt="Themes" src="https://img.shields.io/badge/THEMES-6_VARIANTS-DB2777?style=flat-square&logo=gnometerminal&logoColor=white"> | Six terminal themes and saved per-user preferences |
| <img alt="Shell integration" src="https://img.shields.io/badge/SHELL-BASH_ZSH_FISH-0891B2?style=flat-square&logo=gnubash&logoColor=white"> | Completion definitions for Bash, Zsh, and Fish |
| <img alt="Documentation" src="https://img.shields.io/badge/DOCUMENTATION-WIKI-475569?style=flat-square&logo=gitbook&logoColor=white"> | Command reference, installation guides, compatibility notes, troubleshooting, and build instructions |
| <img alt="Native trust" src="https://img.shields.io/badge/APT_TRUST-NATIVE-15803D?style=flat-square&logo=debian&logoColor=white"> | Keeps APT repository authentication and dpkg package state |

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/download.svg" width="19" height="19" alt=""> Quick start

### Install the published Debian package

The Aqua 0.6.1 GitHub release currently provides an **amd64** package:

1. Download <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm_0.6.1_amd64.deb">aqua-pm_0.6.1_amd64.deb</a>.
2. Open a terminal in the download directory.
3. Install it with APT:

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
~~~

4. Check that Aqua can see the required system tools:

~~~sh
aqua version
aqua doctor
aqua help
~~~

**Architecture warning:** the published 0.6.1 package is for amd64 only. Do not install it on ARM or another architecture. See the <a href="docs/INSTALLATION.md">installation guide</a> for source-build instructions.

### Verify the release before installing

Download the package, SHA256SUMS, SHA256SUMS-1.asc, and aqua-public-key.asc from the <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1">release page</a>. Check the public-key fingerprint independently before importing it:

~~~sh
gpg --show-keys --with-fingerprint aqua-public-key.asc
~~~

Expected primary fingerprint:

~~~text
BC27 C340 2488 7987 53B9 CB7E 3F8A BD67 B359 D374
~~~

After confirming the fingerprint through a trusted channel:

~~~sh
gpg --import aqua-public-key.asc
gpg --verify SHA256SUMS-1.asc SHA256SUMS
sha256sum --check SHA256SUMS
~~~

The current GitHub asset name for the detached signature is SHA256SUMS-1.asc. The signature authenticates the manifest; the manifest verifies the release files. Never share or upload a private GPG key.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/pc-display.svg" width="19" height="19" alt=""> Supported systems

Aqua targets Linux distributions that provide **APT and dpkg**. **Percent Linux (default)** is the primary first-party target. Since Percent Linux does not yet have a published installable release, validation on the finished distribution is still pending.

### APT-based distributions

| Distribution | Recognition badge | Support status |
|---|---|---|
| **Percent Linux (default)** | <img alt="Percent Linux" src="https://img.shields.io/badge/PERCENT_LINUX-DEFAULT-1D4ED8?style=for-the-badge&logo=linux&logoColor=white"> | <img alt="Primary target; validation pending" src="https://img.shields.io/badge/PRIMARY_TARGET-VALIDATION_PENDING-2563EB?style=flat-square"> |
| Debian | <img alt="Debian" src="https://img.shields.io/badge/DEBIAN-LINUX-CE0058?style=for-the-badge&logo=debian&logoColor=white"> | <img alt="Debian 13 amd64 development environment validated" src="https://img.shields.io/badge/DEV_ENV-VALIDATED-15803D?style=flat-square"> |
| Ubuntu | <img alt="Ubuntu" src="https://img.shields.io/badge/UBUNTU-LINUX-E95420?style=for-the-badge&logo=ubuntu&logoColor=white"> | <img alt="Expected compatible; not every release tested" src="https://img.shields.io/badge/EXPECTED_COMPATIBILITY-NOT_ALL_RELEASES_TESTED-D97706?style=flat-square"> |
| Linux Mint | <img alt="Linux Mint" src="https://img.shields.io/badge/LINUX_MINT-UBUNTU_BASED-86BE43?style=for-the-badge&logo=linuxmint&logoColor=white"> | <img alt="Expected compatible when APT and dpkg are available" src="https://img.shields.io/badge/EXPECTED_COMPATIBILITY-APT%20%2B%20DPKG-D97706?style=flat-square"> |
| Pop!_OS | <img alt="Pop!_OS" src="https://img.shields.io/badge/POP_OS-LINUX-48B9C7?style=for-the-badge&logo=popos&logoColor=white"> | <img alt="Expected compatible; not individually certified" src="https://img.shields.io/badge/EXPECTED_COMPATIBILITY-NOT_CERTIFIED-D97706?style=flat-square"> |
| Kali Linux | <img alt="Kali Linux" src="https://img.shields.io/badge/KALI-SECURITY_LINUX-268BEE?style=for-the-badge&logo=kalilinux&logoColor=white"> | <img alt="Expected compatible; not individually certified" src="https://img.shields.io/badge/EXPECTED_COMPATIBILITY-NOT_CERTIFIED-D97706?style=flat-square"> |
| Raspberry Pi OS | <img alt="Raspberry Pi OS" src="https://img.shields.io/badge/RASPBERRY_PI_OS-LINUX-C51A4A?style=for-the-badge&logo=raspberrypi&logoColor=white"> | <img alt="Build for device architecture; amd64 binary is not compatible" src="https://img.shields.io/badge/SOURCE_BUILD-DEVICE_ARCHITECTURE-64748B?style=flat-square"> |

**Compatibility note:** “Expected compatible” describes the package-management interfaces Aqua uses. It is not a claim that every distribution version, hardware model, repository configuration, or desktop environment has been tested. Run <code>aqua doctor</code> on the target system.

### Other package ecosystems and operating systems

Aqua 0.6.1 is an APT/dpkg frontend. It does not support these package ecosystems:

<p>
  <img alt="Fedora / DNF" src="https://img.shields.io/badge/FEDORA-DNF_NOT_SUPPORTED-3C6EB4?style=for-the-badge&logo=fedora&logoColor=white">
  <img alt="Arch Linux / pacman" src="https://img.shields.io/badge/ARCH_LINUX-PACMAN_NOT_SUPPORTED-1793D1?style=for-the-badge&logo=archlinux&logoColor=white">
  <img alt="Alpine Linux / apk" src="https://img.shields.io/badge/ALPINE-APK_NOT_SUPPORTED-0D597F?style=for-the-badge&logo=alpinelinux&logoColor=white">
  <img alt="NixOS / Nix" src="https://img.shields.io/badge/NIXOS-NIX_NOT_SUPPORTED-5277C3?style=for-the-badge&logo=nixos&logoColor=white">
</p>
<p>
  <img alt="Windows not supported" src="https://img.shields.io/badge/WINDOWS-NOT_SUPPORTED-0078D4?style=flat-square&logo=windows&logoColor=white">
  <img alt="macOS not supported" src="https://img.shields.io/badge/MACOS-NOT_SUPPORTED-555555?style=flat-square&logo=apple&logoColor=white">
  <img alt="BSD not supported" src="https://img.shields.io/badge/BSD-NOT_SUPPORTED-AB2B28?style=flat-square&logo=freebsd&logoColor=white">
</p>

This includes Fedora, RHEL, Rocky Linux, AlmaLinux, openSUSE, Arch Linux, Manjaro, Alpine Linux, NixOS, Windows, macOS, and BSD systems.

### CPU architectures

The published 0.6.1 binary is **amd64**. The source packaging script contains mappings for <code>amd64</code>, <code>arm64</code>, <code>armhf</code>, <code>armel</code>, <code>i386</code>, <code>ppc64el</code>, <code>ppc64</code>, <code>s390x</code>, <code>riscv64</code>, <code>loong64</code>, <code>mipsel</code>, and <code>mips64el</code>. These mappings do not mean prebuilt binaries are published or that every target has been independently tested.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/terminal.svg" width="19" height="19" alt=""> Command center

Aqua groups common tasks into a few simple command families. Use <code>aqua help</code> for the built-in guide or open the full <a href="docs/COMMANDS.md">Command Reference</a>.

### <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/box-seam.svg" width="17" height="17" alt=""> Package operations

~~~sh
aqua install htop
aqua remove htop
aqua purge htop
aqua download htop
aqua search terminal
aqua info htop
aqua policy htop
aqua depends htop
aqua rdepends htop
~~~

### <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/list-check.svg" width="17" height="17" alt=""> Lists and package marks

~~~sh
aqua list --installed
aqua list --upgradable
aqua list --manual
aqua list --held

aqua hold package-name
aqua unhold package-name
~~~

### <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/arrow-repeat.svg" width="17" height="17" alt=""> System maintenance

~~~sh
aqua update
aqua upgrade
aqua full-upgrade
aqua autoremove
aqua clean
aqua check
aqua verify
~~~

### <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/search.svg" width="17" height="17" alt=""> Repositories, security, and history

~~~sh
aqua repos
aqua repos --all
aqua security
aqua history
aqua history 20
~~~

### <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/lightning-charge.svg" width="17" height="17" alt=""> Download profile

~~~sh
aqua speed
aqua speed status
aqua speed test
aqua speed apply
aqua speed reset
~~~

The optional profile skips translated package-description indexes and configures APT retries. It does not increase internet throughput, change package payloads, or weaken signature checks.

### <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/palette.svg" width="17" height="17" alt=""> Themes and Munchy

~~~sh
aqua theme list
aqua theme set ocean
aqua theme set sakura
aqua theme set sunset
aqua theme set forest
aqua theme set lavender
aqua theme set mono

aqua art
aqua art all
aqua demo
~~~

| Theme badge | Style |
|---|---|
| <img alt="Ocean theme" src="https://img.shields.io/badge/OCEAN-DEFAULT-2563EB?style=flat-square"> | Percent Linux blues, cyan, and ice — the default |
| <img alt="Sakura theme" src="https://img.shields.io/badge/SAKURA-PINK-DB2777?style=flat-square"> | Soft pink, rose, and lavender |
| <img alt="Sunset theme" src="https://img.shields.io/badge/SUNSET-WARM-ORANGE-EA580C?style=flat-square"> | Orange, coral, and gold |
| <img alt="Forest theme" src="https://img.shields.io/badge/FOREST-EMERALD-15803D?style=flat-square"> | Emerald, mint, and green |
| <img alt="Lavender theme" src="https://img.shields.io/badge/LAVENDER-VIOLET-8B5CF6?style=flat-square"> | Violet, periwinkle, and lilac |
| <img alt="Mono theme" src="https://img.shields.io/badge/MONO-GRAYSCALE-475569?style=flat-square"> | Grayscale with a small accent |

Set your theme as your regular user, without sudo:

~~~sh
aqua theme set ocean
~~~

### <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/activity.svg" width="17" height="17" alt=""> System diagnostics

~~~sh
aqua doctor
aqua version
aqua help
~~~

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/book-half.svg" width="19" height="19" alt=""> Aqua Wiki

The project documentation is maintained in this repository under <code>docs/</code>. It is the versioned, searchable knowledge base for installation, daily use, debugging, and development.

| Documentation badge | Wiki page | Contents |
|---|---|---|
| <img alt="Wiki home" src="https://img.shields.io/badge/INDEX-WIKI-0F766E?style=flat-square&logo=gitbook&logoColor=white"> | <a href="docs/README.md">Wiki home</a> | Documentation index and contribution guidance |
| <img alt="Installation" src="https://img.shields.io/badge/INSTALL-GUIDE-2563EB?style=flat-square&logo=linux&logoColor=white"> | <a href="docs/INSTALLATION.md">Installation</a> | Percent Linux, Debian, Ubuntu, Mint, Pop!_OS, Kali, and Raspberry Pi OS |
| <img alt="Compatibility" src="https://img.shields.io/badge/PLATFORMS-MATRIX-0F766E?style=flat-square&logo=debian&logoColor=white"> | <a href="docs/COMPATIBILITY.md">Compatibility</a> | Distribution matrix, unsupported systems, and architecture notes |
| <img alt="Commands" src="https://img.shields.io/badge/CLI-COMMANDS-7C3AED?style=flat-square&logo=gnometerminal&logoColor=white"> | <a href="docs/COMMANDS.md">Command reference</a> | Detailed command and subcommand guide |
| <img alt="Troubleshooting" src="https://img.shields.io/badge/DEBUG-GUIDE-DC6B20?style=flat-square&logo=linux&logoColor=white"> | <a href="docs/TROUBLESHOOTING.md">Troubleshooting</a> | Diagnostics, common errors, and recovery guidance |
| <img alt="Build" src="https://img.shields.io/badge/BUILD-SOURCE-0891B2?style=flat-square&logo=go&logoColor=white"> | <a href="docs/BUILDING.md">Build from source</a> | Go setup, tests, local builds, and Debian packaging |
| <img alt="Security" src="https://img.shields.io/badge/SECURITY-MODEL-15803D?style=flat-square&logo=gnupg&logoColor=white"> | <a href="docs/SECURITY.md">Security model</a> | Trust model, verification, limitations, and responsible reporting |
| <img alt="FAQ" src="https://img.shields.io/badge/FAQ-HELP-64748B?style=flat-square&logo=gitbook&logoColor=white"> | <a href="docs/FAQ.md">FAQ</a> | Common questions about Aqua |

### Need help?

1. Run <code>aqua doctor</code>.
2. Read the <a href="docs/TROUBLESHOOTING.md">Troubleshooting guide</a>.
3. Search existing <a href="https://github.com/irahax/Aqua/issues">GitHub issues</a>.
4. If needed, <a href="https://github.com/irahax/Aqua/issues/new">open an issue</a> with your Aqua version, distribution, architecture, command, and error output. Remove secrets and personal information first.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/shield-lock.svg" width="19" height="19" alt=""> Security first

Aqua is designed to work with the host's package-management security model:

- Package-changing operations show an APT simulation and require interactive confirmation.
- Non-interactive package mutations are refused.
- Package names are passed as process arguments rather than interpolated into shell commands.
- Unsafe terminal control characters in displayed metadata are sanitized.
- APT repository authentication and package signature checks remain enabled and controlled by the host.
- Aqua does not install packages from unauthenticated repositories or configure a third-party repository in version 0.6.1.

**Important limitations:** Aqua is not a sandbox for package maintainer scripts. <code>aqua security</code> is a focused configuration review, not a full security scanner. <code>aqua verify</code> is limited to checks available from dpkg and installed-package checksums. Read the <a href="docs/SECURITY.md">Security Model</a>.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/code-square.svg" width="19" height="19" alt=""> Build and test

Requirements: Go 1.22 or later, APT, dpkg, and Debian packaging tools.

~~~sh
sudo apt install golang-go build-essential dpkg-dev

go test ./...
go test -race ./...
go vet ./...

./package-deb.sh
~~~

The packaging script builds for the architecture reported by <code>dpkg --print-architecture</code>. Read <a href="docs/BUILDING.md">Build from Source</a> before building for a different architecture.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/diagram-3.svg" width="19" height="19" alt=""> How Aqua works

~~~text
                 Aqua CLI
     commands · terminal UI · diagnostics
                    |
                    v
           Native APT command tools
                    |
                    v
       dpkg database · .deb packages
                    |
                    v
     Distribution-configured signed sources
~~~

Aqua provides the interface and extra diagnostics. APT remains responsible for repository authentication, dependency resolution, and package transport; dpkg remains the package database.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/archive.svg" width="19" height="19" alt=""> Release downloads

**Current release: <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1">Aqua 0.6.1</a>**

| Release asset | Description |
|---|---|
| <img alt="Debian package" src="https://img.shields.io/badge/DEB-AMD64-2563EB?style=flat-square&logo=debian&logoColor=white"> | <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm_0.6.1_amd64.deb">Debian package</a> |
| <img alt="Source archive" src="https://img.shields.io/badge/SOURCE-ZIP-475569?style=flat-square&logo=git&logoColor=white"> | <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm-0.6.1-clean-source.zip">Clean source archive</a> |
| <img alt="Checksums" src="https://img.shields.io/badge/SHA256-CHECKSUMS-0F766E?style=flat-square&logo=gnupg&logoColor=white"> | <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/SHA256SUMS">SHA256SUMS</a> |
| <img alt="OpenPGP signature" src="https://img.shields.io/badge/OPENPGP-SIGNATURE-15803D?style=flat-square&logo=gnupg&logoColor=white"> | <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/SHA256SUMS-1.asc">Detached signature</a> |
| <img alt="Public key" src="https://img.shields.io/badge/GPG-PUBLIC_KEY-64748B?style=flat-square&logo=gnupg&logoColor=white"> | <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-public-key.asc">Maintainer public key</a> |

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/signpost-split.svg" width="19" height="19" alt=""> Project direction

The current focus is to make the package manager dependable, understandable, and well documented before expanding the surrounding Percent Linux installation experience.

Planned work should be tracked in GitHub Issues and clearly marked as planned until it is implemented and tested. Aqua 0.6.1 does not yet provide an automatic self-updater, GUI, rollback snapshots, or a separately configured Aqua APT repository.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/people.svg" width="19" height="19" alt=""> Contributing

Bug reports, documentation fixes, compatibility testing, and focused code contributions are welcome.

- Read <a href="CONTRIBUTING.md">CONTRIBUTING.md</a>.
- Review the <a href="CHANGELOG.md">Changelog</a>.
- Read the <a href="SECURITY.md">Security Policy</a> before reporting security-sensitive behavior.
- Keep pull requests focused and include test results.

## <img src="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.3/icons/file-earmark-text.svg" width="19" height="19" alt=""> License

Aqua source code is licensed under the <a href="LICENSE">MIT License</a>. Third-party software retains its respective license.

---

<p align="center">
  <strong>Made with care by IrahaX in Iran.</strong><br>
  For Percent Linux and the wider Debian-based GNU/Linux community.
</p>

<p align="center">
  <em>Be kind to your packages. Munchy is watching.</em>
</p>
