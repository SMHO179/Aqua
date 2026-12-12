# Aqua Wiki

<p align="left">
  <img src="../assets/icons/wiki.svg" width="56" alt="Aqua documentation">
</p>

Aqua's documentation lives in this repository under <code>docs/</code>. This wiki is the user and developer handbook for Aqua 0.6.1: installation, commands, supported platforms, practical workflows, configuration, troubleshooting, architecture, and security.

<p>
  <a href="../README.md"><img alt="Project home" src="https://img.shields.io/badge/PROJECT_HOME-AQUA-2563eb?style=flat-square"></a>
  <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1"><img alt="Documentation version" src="https://img.shields.io/badge/DOCUMENTED_RELEASE-0.6.1-0f766e?style=flat-square"></a>
</p>

## Start here

| Icon | Guide | Best for |
|:---:|---|---|
| <img src="../assets/icons/install.svg" width="30" alt="Install"> | [Installation guide](INSTALLATION.md) | Installing Aqua on Percent Linux and compatible APT-based distributions |
| <img src="../assets/icons/platform.svg" width="30" alt="Platforms"> | [Compatibility matrix](COMPATIBILITY.md) | Checking distribution, package ecosystem, architecture, and validation status |
| <img src="../assets/icons/terminal.svg" width="30" alt="Terminal"> | [Command reference](COMMANDS.md) | Learning every command, alias, argument, and safety behavior |
| <img src="../assets/icons/package.svg" width="30" alt="Workflows"> | [Practical workflows](WORKFLOWS.md) | Performing common package-management tasks step by step |
| <img src="../assets/icons/tools.svg" width="30" alt="Configuration"> | [Configuration](CONFIGURATION.md) | Theme preferences, XDG paths, and the optional APT download profile |
| <img src="../assets/icons/info.svg" width="30" alt="Architecture"> | [Architecture](ARCHITECTURE.md) | Understanding Aqua's runtime, external tools, source layout, and trust boundaries |
| <img src="../assets/icons/faq.svg" width="30" alt="Troubleshooting"> | [Troubleshooting](TROUBLESHOOTING.md) | Diagnosing install, package, repository, and configuration errors |
| <img src="../assets/icons/build.svg" width="30" alt="Build"> | [Build from source](BUILDING.md) | Testing, compiling, and creating a Debian package |
| <img src="../assets/icons/shield.svg" width="30" alt="Security"> | [Security model](SECURITY.md) | Understanding APT trust, privilege behavior, and release verification |
| <img src="../assets/icons/community.svg" width="30" alt="FAQ"> | [Frequently asked questions](FAQ.md) | Finding short answers about Aqua and its current limitations |

## Choose your starting point

- **New user:** start with [Installation](INSTALLATION.md), then read [Practical workflows](WORKFLOWS.md).
- **Looking for a command:** open the [Command reference](COMMANDS.md).
- **Something failed:** run <code>aqua doctor</code> and follow [Troubleshooting](TROUBLESHOOTING.md).
- **Changing a theme or download profile:** read [Configuration](CONFIGURATION.md).
- **Building or modifying Aqua:** read [Architecture](ARCHITECTURE.md) and [Build from source](BUILDING.md).
- **Checking platform support:** use the [Compatibility matrix](COMPATIBILITY.md).

## Quick diagnostic bundle

Run these commands when opening a support request:

~~~sh
aqua version
aqua doctor
dpkg --print-architecture
cat /etc/os-release
~~~

Include the exact Aqua command that failed and the full error output. Remove personal data, private repository URLs, passwords, and access tokens before posting logs.

## Documentation principles

**Version-aware.** These pages describe the 0.6.1 release. Commands and behavior may change in later versions.

**Evidence-based.** A distribution being based on Debian does not mean every release and architecture has been tested. Compatibility status is stated explicitly.

**APT-native.** Aqua operates the host's APT and dpkg tools. It does not replace the package database or repository-authentication mechanism.

**Security-conscious.** Do not disable repository signature verification or allow unauthenticated packages to work around an installation error.

---

<p align="center">
  <a href="../README.md">Project home</a> ·
  <a href="https://github.com/irahax/Aqua/issues">Report a problem</a> ·
  <a href="../CONTRIBUTING.md">Contribute</a>
</p>
