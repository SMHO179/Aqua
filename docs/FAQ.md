# <img src="../assets/icons/faq.svg" width="32" alt=""> Frequently Asked Questions

This FAQ describes Aqua 0.6.1. For detailed steps, use the [Wiki home](README.md) to find the full guide.

## What is Aqua?

Aqua is a themed command-line frontend for the APT and dpkg tools already provided by a Debian-family Linux system. It does not replace APT, implement its own dependency resolver, or maintain a parallel package database.

## Which system should I use?

**Percent Linux (default)** is Aqua's primary first-party target. The distribution does not yet have a published installable release, so compatibility validation on its final image is pending.

Debian 13 amd64 is the development environment validated for the Aqua 0.6.1 release. Ubuntu, Linux Mint, Pop!_OS, Kali Linux, and Raspberry Pi OS are compatibility targets because they use APT/dpkg; not every release or CPU architecture has been individually tested.

See the [Compatibility Matrix](COMPATIBILITY.md).

## Can I install Aqua on Fedora, Arch, Alpine, or NixOS?

No. Aqua 0.6.1 is designed for APT and dpkg. It does not support DNF/RPM, pacman, apk, or Nix. It is not a Windows, macOS, or BSD application.

## Why does the release only have an amd64 package?

The published Aqua 0.6.1 binary is built for Debian's amd64 architecture (x86-64). The source package script contains mappings for additional Debian architectures, but a mapping is not a prebuilt binary or a test certification. Build from source and test on the target architecture if you are using ARM or another supported target.

## How do I install Aqua?

Download the DEB from the [Aqua 0.6.1 release](https://github.com/irahax/Aqua/releases/tag/v0.6.1), open a terminal in the download directory, and run:

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
~~~

Then check:

~~~sh
aqua version
aqua doctor
~~~

See [Installation](INSTALLATION.md) for verification and distribution-specific notes.

## Does Aqua have its own package repository?

No. Aqua 0.6.1 is distributed through GitHub Releases as a Debian package and source archive. It does not configure or publish an Aqua APT repository.

## Does Aqua manage APT sources?

No. <code>aqua repos</code> reads the host's configured APT sources and displays active entries. <code>aqua repos --all</code> also includes disabled entries. Both commands are read-only; Aqua does not add or edit sources or signing keys.

## Why does Aqua show a simulation before package operations?

Package installation and removal can change many system packages and dependencies. Aqua asks APT for a simulated plan, displays the proposed changes, then asks for interactive confirmation before executing selected operations.

Hold and unhold also ask for confirmation, but do not use the same APT simulation flow.

## Can I automate package changes through a pipe?

Aqua 0.6.1 intentionally refuses package-changing operations when standard input is not an interactive terminal. Do not pipe an automatic “yes” into Aqua to bypass this safeguard.

## Does <code>aqua speed apply</code> make downloads faster?

Not necessarily. It creates an Aqua-managed APT configuration file that skips translated package-description indexes and configures three APT retries. It does not increase network throughput or change .deb package payloads. A responsive repository mirror is usually a bigger factor.

## Where are themes stored?

Aqua stores the selected theme in the user's configuration directory:

- Default: <code>~/.config/aqua/config.json</code>
- When XDG_CONFIG_HOME is set: <code>$XDG_CONFIG_HOME/aqua/config.json</code>

Set themes as your normal user, without sudo:

~~~sh
aqua theme list
aqua theme set ocean
~~~

Available themes are <code>ocean</code>, <code>sakura</code>, <code>sunset</code>, <code>forest</code>, <code>lavender</code>, and <code>mono</code>.

## Where does Aqua store its optional download profile?

The file is <code>/etc/apt/apt.conf.d/90aqua-performance</code>. Run <code>aqua speed reset</code> to remove the profile created by Aqua. Aqua refuses to overwrite or remove a file at that path unless it is marked as Aqua-managed.

## Where is Munchy?

Munchy is Aqua's mascot. The original source archive contains the artwork at <code>assets/munchy.png</code>. The repository README uses an optimized WebP version under <code>assets/munchy.webp</code>.

## How do I remove Aqua?

Use APT:

~~~sh
sudo apt remove aqua-pm
~~~

This removes the Aqua application package, not the APT/dpkg tools.

## How can I help?

Read [CONTRIBUTING.md](../CONTRIBUTING.md), review open [GitHub issues](https://github.com/irahax/Aqua/issues), and submit focused bug reports, documentation fixes, compatibility results, or pull requests.
