# Installation Guide

<p>
  <img src="../assets/icons/install.svg" width="56" alt="Aqua installation">
</p>

This guide covers the Aqua 0.6.1 release. Aqua is an APT/dpkg frontend, not a universal package manager. The published binary is a Debian package for **amd64 (x86-64)**.

## Before you install

| Requirement | Details |
|---|---|
| Operating system | Linux distribution with APT and dpkg |
| Published binary | <code>aqua-pm_0.6.1_amd64.deb</code> |
| Architecture | amd64 only |
| Privileges | Administrator access for installing Aqua and changing system packages |
| Runtime package tools | apt-get, apt-cache, apt-mark, apt, dpkg |
| Privilege helper | sudo when Aqua is not already running as root |

Check your architecture before downloading:

~~~sh
dpkg --print-architecture
~~~

If the result is not <code>amd64</code>, do not install the published 0.6.1 DEB. Follow [Build from source](BUILDING.md) to create a package for a supported build architecture.

## 1. Percent Linux (default)

<img src="../assets/icons/percent-linux.svg" width="40" alt="Percent Linux">

**Percent Linux is Aqua's primary first-party target.** The Percent Linux distribution does not yet have a published installable release, so the steps below describe the intended installation path for an amd64 Percent Linux build that provides APT and dpkg. They must be validated on the first installable Percent Linux image before this platform is marked tested.

1. Download the package from the [Aqua 0.6.1 release](https://github.com/irahax/Aqua/releases/tag/v0.6.1).
2. Open a terminal in the download directory.
3. Install the local package:

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
~~~

4. Verify the installation:

~~~sh
aqua version
aqua doctor
aqua help
~~~

## 2. Debian 13

<img src="https://cdn.simpleicons.org/debian/CE0058" width="34" alt="Debian">

Debian 13 amd64 is the development environment used to validate the Aqua 0.6.1 release.

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua version
aqua doctor
~~~

## 3. Ubuntu

<img src="https://cdn.simpleicons.org/ubuntu/E95420" width="34" alt="Ubuntu">

Ubuntu uses APT and dpkg. Individual Ubuntu versions have not all been tested by the Aqua 0.6.1 release. On an amd64 installation:

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
~~~

## 4. Linux Mint

<img src="https://cdn.simpleicons.org/linuxmint/86BE43" width="34" alt="Linux Mint">

Linux Mint editions are based on Ubuntu or Debian and use APT/dpkg. Compatibility depends on the edition and its base. On amd64:

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
~~~

## 5. Pop!_OS

<img src="https://cdn.simpleicons.org/popos/48B9C7" width="34" alt="Pop!_OS">

Pop!_OS is Ubuntu-based and uses APT/dpkg. It is an expected compatibility target, not an individually certified 0.6.1 platform.

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
~~~

## 6. Kali Linux

<img src="https://cdn.simpleicons.org/kalilinux/268BEE" width="34" alt="Kali Linux">

Kali is Debian-based and uses APT/dpkg. Use Kali's normal system update guidance and repositories. This compatibility expectation is not a certification of every Kali release.

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
aqua doctor
~~~

## 7. Raspberry Pi OS

<img src="https://cdn.simpleicons.org/raspberrypi/C51A4A" width="34" alt="Raspberry Pi">

Raspberry Pi OS uses APT/dpkg, but many Raspberry Pi installations are ARM-based. The 0.6.1 release asset is **amd64 only**. Do not install that DEB on arm64 or armhf devices. Check the device architecture and build from source:

~~~sh
dpkg --print-architecture
~~~

Then follow [Build from source](BUILDING.md). The source package script contains mappings for several Debian architectures, but a mapping is not proof of a tested binary on every device.

## Verify release files

Download the package, source archive, checksum manifest, detached signature, and public key from the [official release page](https://github.com/irahax/Aqua/releases/tag/v0.6.1).

Current release assets:

- <code>aqua-pm_0.6.1_amd64.deb</code>
- <code>aqua-pm-0.6.1-clean-source.zip</code>
- <code>SHA256SUMS</code>
- <code>SHA256SUMS-1.asc</code> — current GitHub asset name for the detached signature
- <code>aqua-public-key.asc</code>

Inspect the public key first:

~~~sh
gpg --show-keys --with-fingerprint aqua-public-key.asc
~~~

Expected primary fingerprint:

~~~text
BC27 C340 2488 7987 53B9 CB7E 3F8A BD67 B359 D374
~~~

Confirm the full fingerprint independently through a trusted channel. Only then import the public key and verify the signed manifest:

~~~sh
gpg --import aqua-public-key.asc
gpg --verify SHA256SUMS-1.asc SHA256SUMS
sha256sum --check SHA256SUMS
~~~

The OpenPGP signature authenticates the manifest. The SHA-256 checks then confirm that the downloaded package and source archive match the signed manifest. Do not trust an unsigned checksum file by itself.

**Never upload or share a GPG private key.** Only the public key belongs in the repository and release assets.

## After installation

~~~sh
aqua version
aqua doctor
aqua theme list
aqua help
~~~

Read [Practical workflows](WORKFLOWS.md) to get started, [Command reference](COMMANDS.md) for all commands, or [Troubleshooting](TROUBLESHOOTING.md) if something fails.

## Uninstall

Use APT to remove the application package:

~~~sh
sudo apt remove aqua-pm
~~~

APT and dpkg remain installed. Aqua's optional download profile, if you separately enabled it, can be removed with <code>aqua speed reset</code> before uninstalling.
