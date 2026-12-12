# Aqua Wiki

Welcome to the Aqua documentation hub. These pages are the project-maintained, repository-hosted wiki for Aqua 0.6.x. They describe the released 0.6.1 behavior; features not present in the source are not documented as available.

## Start here

| Page | What it covers |
|---|---|
| [Installation guide](INSTALLATION.md) | Install Aqua on Percent Linux and compatible APT-based distributions |
| [Compatibility matrix](COMPATIBILITY.md) | Supported distribution families, architecture notes, and test status |
| [Command reference](COMMANDS.md) | Every command and subcommand implemented in Aqua 0.6.1 |
| [Troubleshooting](TROUBLESHOOTING.md) | Diagnostics, common errors, and safe recovery steps |
| [Build from source](BUILDING.md) | Go requirements, tests, local builds, and Debian packaging |
| [Security model](SECURITY.md) | APT trust, privilege boundaries, verification limits, and reporting |

## Documentation principles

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
