<!-- Aqua Package Manager | Maintained by IrahaX for Percent Linux -->

<p align="center">
  <img src="assets/munchy.webp" alt="Munchy, the Aqua mascot, peeking out of a cardboard box" width="270">
</p>

<h1 align="center">Aqua Package Manager</h1>

<p align="center">
  <strong>A friendlier command line for APT.</strong><br>
  A polished, cat-powered frontend for Debian-family GNU/Linux systems.
</p>

<p align="center">
  <a href="https://github.com/irahax/Aqua/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/irahax/Aqua?display_name=tag&color=2563eb"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/github/license/irahax/Aqua?color=16a34a"></a>
  <a href="https://go.dev/dl/"><img alt="Go 1.22+" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white"></a>
  <a href="https://github.com/irahax/Aqua/issues"><img alt="Issues" src="https://img.shields.io/github/issues/irahax/Aqua?color=ea580c"></a>
  <a href="https://github.com/irahax/Aqua/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/irahax/Aqua?style=social"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#supported-systems">Supported systems</a> ·
  <a href="#command-center">Commands</a> ·
  <a href="docs/README.md">Wiki & documentation</a> ·
  <a href="#security-first">Security</a>
</p>

---

## What is Aqua?

**Aqua** is an independent package-management frontend created by **IrahaX** for **Percent Linux**. It brings a colorful terminal experience, useful package tools, diagnostics, and the Munchy mascot to systems that use APT and dpkg.

Aqua works with the package manager already on your system. It keeps native Debian packages, APT repositories, dependency resolution, repository authentication, and the dpkg database. It does **not** create a second package database or replace APT.

> **The idea:** make everyday package management feel clearer and more welcoming — without hiding what the system is doing.

## ✨ Highlights

| Area | What Aqua brings |
|---|---|
| 📦 Package care | Install, remove, purge, download, search, inspect, hold, and unhold packages |
| ⚙️ System maintenance | Refresh indexes, upgrade packages, clean caches, and check dependencies |
| 🔎 Diagnostics | Inspect repositories, check package integrity, review selected APT trust settings, and run system checks |
| 🎨 Personalization | Six terminal themes and saved per-user preferences |
| 🐾 Personality | Munchy mascot art and an animated terminal progress display |
| ⌨️ Shell integration | Completion definitions for Bash, Zsh, and Fish |
| 📚 Documentation | Command reference, installation guides, compatibility notes, troubleshooting, and build instructions |
| 🔐 Native trust | Keeps APT repository authentication and dpkg package state |

## 🚀 Quick start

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

## 🖥️ Supported systems

Aqua targets Linux distributions that provide **APT and dpkg**. **Percent Linux (default)** is the primary first-party target. Since Percent Linux does not yet have a published installable release, validation on the finished distribution is still pending.

| System | Position | 0.6.1 compatibility note |
|---|---|---|
| **Percent Linux (default)** | **Primary / first-party target** | Intended target; validation on a released Percent Linux build is pending |
| Debian | Upstream base | Validated in the Debian 13 amd64 development environment |
| Ubuntu | Debian-derived | Expected compatible; not every release has been tested |
| Linux Mint | Ubuntu- or Debian-based editions | Expected compatible when APT and dpkg are available |
| Pop!_OS | Ubuntu-based | Expected compatible; not individually certified |
| Kali Linux | Debian-based | Expected compatible; not individually certified |
| Raspberry Pi OS | Debian-based | APT/dpkg family is compatible; build for the device architecture |

“Expected compatible” describes the package-management interfaces Aqua uses. It is not a claim that every distribution version, hardware model, repository configuration, or desktop environment has been tested. Run <code>aqua doctor</code> on the target system.

### Package ecosystem compatibility

| Package ecosystem | Status |
|---|---|
| APT + dpkg / Debian packages | **Targeted** |
| RPM / DNF / Zypper | Not supported |
| pacman | Not supported |
| apk | Not supported |
| Nix | Not supported |
| Windows, macOS, BSD | Not supported |

Aqua is not intended for Fedora, RHEL, Rocky Linux, AlmaLinux, openSUSE, Arch Linux, Manjaro, Alpine Linux, NixOS, or non-Linux operating systems.

### CPU architectures

The published 0.6.1 binary is **amd64**. The source packaging script contains mappings for <code>amd64</code>, <code>arm64</code>, <code>armhf</code>, <code>armel</code>, <code>i386</code>, <code>ppc64el</code>, <code>ppc64</code>, <code>s390x</code>, <code>riscv64</code>, <code>loong64</code>, <code>mipsel</code>, and <code>mips64el</code>. These mappings do not mean prebuilt binaries are published or that every target has been independently tested.

## 🧭 Command center

Aqua groups common tasks into a few simple command families. Use <code>aqua help</code> for the built-in guide or open the full <a href="docs/COMMANDS.md">Command Reference</a>.

### 📦 Packages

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

### 📋 Lists and package marks

~~~sh
aqua list --installed
aqua list --upgradable
aqua list --manual
aqua list --held

aqua hold package-name
aqua unhold package-name
~~~

### 🔄 System maintenance

~~~sh
aqua update
aqua upgrade
aqua full-upgrade
aqua autoremove
aqua clean
aqua check
aqua verify
~~~

### 🔍 Repositories, security, and history

~~~sh
aqua repos
aqua repos --all
aqua security
aqua history
aqua history 20
~~~

### ⚡ Download profile

~~~sh
aqua speed
aqua speed status
aqua speed test
aqua speed apply
aqua speed reset
~~~

The optional profile skips translated package-description indexes and configures APT retries. It does not increase internet throughput, change package payloads, or weaken signature checks.

### 🎨 Themes and Munchy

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

| Theme | Style |
|---|---|
| <code>ocean</code> | Percent Linux blues, cyan, and ice — the default |
| <code>sakura</code> | Soft pink, rose, and lavender |
| <code>sunset</code> | Orange, coral, and gold |
| <code>forest</code> | Emerald, mint, and green |
| <code>lavender</code> | Violet, periwinkle, and lilac |
| <code>mono</code> | Grayscale with a small accent |

Set your theme as your regular user, without sudo:

~~~sh
aqua theme set ocean
~~~

### 🩺 System diagnostics

~~~sh
aqua doctor
aqua version
aqua help
~~~

## 📚 Aqua Wiki

The project documentation is maintained in this repository under <code>docs/</code>. It is the versioned, searchable knowledge base for installation, daily use, debugging, and development.

| Wiki page | Contents |
|---|---|
| <a href="docs/README.md">📖 Wiki home</a> | Documentation index and contribution guidance |
| <a href="docs/INSTALLATION.md">💿 Installation</a> | Percent Linux, Debian, Ubuntu, Mint, Pop!_OS, Kali, and Raspberry Pi OS |
| <a href="docs/COMPATIBILITY.md">🖥️ Compatibility</a> | Distribution matrix, unsupported systems, and architecture notes |
| <a href="docs/COMMANDS.md">⌨️ Command reference</a> | Detailed command and subcommand guide |
| <a href="docs/TROUBLESHOOTING.md">🧰 Troubleshooting</a> | Diagnostics, common errors, and recovery guidance |
| <a href="docs/BUILDING.md">🛠️ Build from source</a> | Go setup, tests, local builds, and Debian packaging |
| <a href="docs/SECURITY.md">🔐 Security model</a> | Trust model, verification, limitations, and responsible reporting |
| <a href="docs/FAQ.md">❔ FAQ</a> | Common questions about Aqua |

### Need help?

1. Run <code>aqua doctor</code>.
2. Read the <a href="docs/TROUBLESHOOTING.md">Troubleshooting guide</a>.
3. Search existing <a href="https://github.com/irahax/Aqua/issues">GitHub issues</a>.
4. If needed, <a href="https://github.com/irahax/Aqua/issues/new">open an issue</a> with your Aqua version, distribution, architecture, command, and error output. Remove secrets and personal information first.

## 🔐 Security first

Aqua is designed to work with the host's package-management security model:

- Package-changing operations show an APT simulation and require interactive confirmation.
- Non-interactive package mutations are refused.
- Package names are passed as process arguments rather than interpolated into shell commands.
- Unsafe terminal control characters in displayed metadata are sanitized.
- APT repository authentication and package signature checks remain enabled and controlled by the host.
- Aqua does not install packages from unauthenticated repositories or configure a third-party repository in version 0.6.1.

**Important limitations:** Aqua is not a sandbox for package maintainer scripts. <code>aqua security</code> is a focused configuration review, not a full security scanner. <code>aqua verify</code> is limited to checks available from dpkg and installed-package checksums. Read the <a href="docs/SECURITY.md">Security Model</a>.

## 🧪 Build and test

Requirements: Go 1.22 or later, APT, dpkg, and Debian packaging tools.

~~~sh
sudo apt install golang-go build-essential dpkg-dev

go test ./...
go test -race ./...
go vet ./...

./package-deb.sh
~~~

The packaging script builds for the architecture reported by <code>dpkg --print-architecture</code>. Read <a href="docs/BUILDING.md">Build from Source</a> before building for a different architecture.

## 🧩 How Aqua works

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

## 📦 Release downloads

**Current release: <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1">Aqua 0.6.1</a>**

| Asset | Description |
|---|---|
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm_0.6.1_amd64.deb">Debian package</a> | amd64 binary package |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm-0.6.1-clean-source.zip">Clean source</a> | Source archive |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/SHA256SUMS">SHA256SUMS</a> | Release checksum manifest |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/SHA256SUMS-1.asc">Detached signature</a> | OpenPGP signature for the manifest |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-public-key.asc">Public key</a> | Maintainer's public key |

## 🗺️ Project direction

The current focus is to make the package manager dependable, understandable, and well documented before expanding the surrounding Percent Linux installation experience.

Planned work should be tracked in GitHub Issues and clearly marked as planned until it is implemented and tested. Aqua 0.6.1 does not yet provide an automatic self-updater, GUI, rollback snapshots, or a separately configured Aqua APT repository.

## 🤝 Contributing

Bug reports, documentation fixes, compatibility testing, and focused code contributions are welcome.

- Read <a href="CONTRIBUTING.md">CONTRIBUTING.md</a>.
- Review the <a href="CHANGELOG.md">Changelog</a>.
- Read the <a href="SECURITY.md">Security Policy</a> before reporting security-sensitive behavior.
- Keep pull requests focused and include test results.

## 📄 License

Aqua source code is licensed under the <a href="LICENSE">MIT License</a>. Third-party software retains its respective license.

---

<p align="center">
  <strong>Made with care by IrahaX in Iran.</strong><br>
  For Percent Linux and the wider Debian-based GNU/Linux community.
</p>

<p align="center">
  <em>Be kind to your packages. Munchy is watching.</em>
</p>
