# Aqua Wiki

<p>
  <img alt="Aqua documentation" src="https://img.shields.io/badge/AQUA-DOCUMENTATION-0F766E?style=for-the-badge&logo=gitbook&logoColor=white">
  <img alt="Documentation version" src="https://img.shields.io/badge/DOCS-V0.6.1-2563EB?style=for-the-badge">
  <img alt="APT and dpkg" src="https://img.shields.io/badge/PLATFORM-APT%20%2B%20DPKG-475569?style=for-the-badge&logo=debian&logoColor=white">
</p>

Welcome to the Aqua documentation hub. These pages are the project-maintained, repository-hosted wiki for Aqua 0.6.x. They describe the released 0.6.1 behavior; features not present in the source are not documented as available.

## Documentation map

| Section badge | Guide | What it covers |
|---|---|---|
| <img alt="Installation" src="https://img.shields.io/badge/INSTALL-2563EB?style=flat-square&logo=linux&logoColor=white"> | [Installation guide](INSTALLATION.md) | Install Aqua on Percent Linux and compatible APT-based distributions |
| <img alt="Compatibility" src="https://img.shields.io/badge/PLATFORMS-0F766E?style=flat-square&logo=debian&logoColor=white"> | [Compatibility matrix](COMPATIBILITY.md) | Supported distribution families, architecture notes, and test status |
| <img alt="Commands" src="https://img.shields.io/badge/CLI-7C3AED?style=flat-square&logo=gnometerminal&logoColor=white"> | [Command reference](COMMANDS.md) | Every command and subcommand implemented in Aqua 0.6.1 |
| <img alt="Troubleshooting" src="https://img.shields.io/badge/DEBUG-DC6B20?style=flat-square&logo=linux&logoColor=white"> | [Troubleshooting](TROUBLESHOOTING.md) | Diagnostics, common errors, and safe recovery steps |
| <img alt="Build" src="https://img.shields.io/badge/BUILD-0891B2?style=flat-square&logo=go&logoColor=white"> | [Build from source](BUILDING.md) | Go requirements, tests, local builds, and Debian packaging |
| <img alt="Security" src="https://img.shields.io/badge/SECURITY-15803D?style=flat-square&logo=gnupg&logoColor=white"> | [Security model](SECURITY.md) | APT trust, privilege boundaries, verification limits, and reporting |
| <img alt="FAQ" src="https://img.shields.io/badge/FAQ-64748B?style=flat-square&logo=gitbook&logoColor=white"> | [Frequently asked questions](FAQ.md) | Common questions about Aqua and its 0.6.1 capabilities |

## Documentation principles

<p>
  <img alt="Version aware" src="https://img.shields.io/badge/VERSION_AWARE-0.6.1-2563EB?style=flat-square">
  <img alt="Evidence based" src="https://img.shields.io/badge/COMPATIBILITY-EVIDENCE_BASED-0F766E?style=flat-square">
  <img alt="APT native" src="https://img.shields.io/badge/ARCHITECTURE-APT_NATIVE-475569?style=flat-square">
  <img alt="Security conscious" src="https://img.shields.io/badge/SECURITY-FIRST-15803D?style=flat-square">
</p>

- **Version-aware:** these instructions are written for Aqua 0.6.1. Later releases may change commands and behavior.
- **Evidence-based:** compatibility is not the same as a successful test on every distribution.
- **APT-native:** Aqua operates the host's APT and dpkg tools. It does not replace the package database.
- **Security-conscious:** never disable repository signature verification to work around an installation error.

## Quick diagnostic

Run these commands when opening a support request:

```sh
aqua version
aqua doctor
dpkg --print-architecture
cat /etc/os-release
```

Include the relevant output, the exact command that failed, and the full error message. Remove personal information, private repository URLs, tokens, and other secrets before posting logs.

---

<p align="center">
  <a href="../README.md">Project home</a> ·
  <a href="https://github.com/irahax/Aqua/issues">Report a problem</a> ·
  <a href="../CONTRIBUTING.md">Contribute</a>
</p>
