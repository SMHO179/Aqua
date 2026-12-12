# Frequently Asked Questions

## Is Aqua a replacement for APT?

No. Aqua is a themed frontend around APT and dpkg. The native package database, dependency resolution, repository configuration, and signature verification remain with the host system.

## Does Aqua have its own package repository?

No. Aqua 0.6.1 does not configure or publish an Aqua APT repository. The release is distributed as a Debian package and source archive through GitHub Releases.

## Which distribution should I select?

For the primary target, select **Percent Linux (default)**. Debian 13 amd64 is the development environment used to validate the 0.6.1 release. Other APT/dpkg distributions are compatibility targets; see the [compatibility matrix](COMPATIBILITY.md).

## Can I install the published package on ARM?

Not the published 0.6.1 binary. The current DEB asset is amd64 only. An ARM user needs to build from source for the device architecture.

## Does Aqua work on Fedora, Arch, or Alpine?

No. Those distributions use different package-management ecosystems (RPM/dnf, pacman, or apk). Aqua 0.6.1 targets APT and dpkg.

## Does `aqua speed apply` make downloads faster?

Not necessarily. It skips translated package-description indexes and adds APT retry configuration. It does not increase network throughput or change .deb download sizes. A responsive repository mirror is usually more important.

## Why does Aqua ask for confirmation?

Package changes affect the operating system. Aqua displays an APT simulation and requires a real interactive confirmation before selected package-changing actions.

## Can I automate package changes through a pipe?

Aqua intentionally refuses non-interactive package mutations in 0.6.1. This is a safety behavior, not an error to bypass.

## Where are themes stored?

Aqua stores a per-user theme preference in the user's configuration directory. Change themes without sudo:

```sh
aqua theme list
aqua theme set ocean
```

## Where is Munchy?

Munchy is Aqua's mascot. The source archive includes the artwork at `assets/munchy.png`; see the project README for the repository logo.

## How can I help?

Read [CONTRIBUTING.md](../CONTRIBUTING.md), review open [issues](https://github.com/irahax/Aqua/issues), and submit focused bug reports or pull requests.
