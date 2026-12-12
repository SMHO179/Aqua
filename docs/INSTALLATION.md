# Installation Guide

This guide covers the Aqua 0.6.1 release. Aqua is an APT/dpkg frontend, not a universal package manager.

## 1. Before you install

The published binary in the 0.6.1 release is:

- Package: `aqua-pm_0.6.1_amd64.deb`
- Architecture: `amd64` (x86-64)
- Runtime: Linux with APT and dpkg
- Privileges: administrator access for installation and package-changing operations

The published DEB is **not** an ARM package. On an ARM device, follow [Build from source](BUILDING.md) instead of trying to install the amd64 file.

## 2. Percent Linux (default)

Percent Linux is Aqua's primary target distribution. As Percent Linux does not yet have a published installable release, these are the intended installation steps for a Percent Linux build that provides APT and dpkg on amd64. Validate them against the first Percent Linux image before declaring the platform tested.

1. Download the amd64 package from the [Aqua 0.6.1 release](https://github.com/irahax/Aqua/releases/tag/v0.6.1).
2. Open a terminal in the download directory.
3. Install the local package:

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
```

4. Check the installation:

```sh
aqua version
aqua doctor
aqua help
```

## 3. Other APT-based distributions

The following instructions use the same local-DEB installation command. They apply only when the system is an amd64 installation with working APT and dpkg. The derivative-specific entries below are compatibility targets, not a claim that every release has been individually tested.

### Debian

Aqua was developed and validated on Debian 13 amd64.

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
```

### Ubuntu

Ubuntu provides APT and dpkg. Individual Ubuntu versions have not all been tested by the Aqua 0.6.1 release.

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
```

### Linux Mint

Linux Mint editions based on Ubuntu or Debian use APT and dpkg. Compatibility depends on the edition and its base.

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
```

### Pop!_OS

Pop!_OS is Ubuntu-based and uses APT/dpkg.

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
```

### Kali Linux

Kali is Debian-based and uses APT/dpkg. Use Kali's normal system update guidance and repositories.

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
```

### Raspberry Pi OS

Raspberry Pi OS uses APT/dpkg, but many Raspberry Pi installations are ARM-based. The 0.6.1 release asset is amd64 only. Do **not** install that file on arm64 or armhf. Build Aqua for the device architecture from source, following [Build from source](BUILDING.md), and check the architecture reported by:

```sh
dpkg --print-architecture
```

## 4. Verify release files before installation

Download these assets from the [release page](https://github.com/irahax/Aqua/releases/tag/v0.6.1):

- `aqua-pm_0.6.1_amd64.deb`
- `aqua-pm-0.6.1-clean-source.zip`
- `SHA256SUMS`
- `SHA256SUMS-1.asc` (the detached signature's current GitHub asset name)
- `aqua-public-key.asc`

First inspect the public key and compare its full fingerprint with the fingerprint published in the project's trusted documentation or another verified channel:

```sh
gpg --show-keys --with-fingerprint aqua-public-key.asc
```

Expected primary fingerprint:

```text
BC27 C340 2488 7987 53B9 CB7E 3F8A BD67 B359 D374
```

Only after confirming the fingerprint independently, import the public key and verify the signed manifest:

```sh
gpg --import aqua-public-key.asc
gpg --verify SHA256SUMS-1.asc SHA256SUMS
sha256sum --check SHA256SUMS
```

The GPG signature authenticates the checksum manifest. The SHA-256 checks then confirm that the downloaded package and source archive match that manifest. Do not treat an unsigned checksum file as trusted by itself.

**Never upload or share your GPG private key.** Only the public key belongs in the repository and release assets.

## 5. Confirm the result

After installation:

```sh
aqua version
aqua doctor
aqua theme list
```

If a command fails, see [Troubleshooting](TROUBLESHOOTING.md). Do not bypass APT authentication or force-install a package built for another architecture.
