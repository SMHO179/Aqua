# Changelog

## Aqua for NixOS 0.1.1

- Reworked the NixOS README with a new project header, install guide, profile-scope explanation, command reference, NixOS module example, cleanup guidance, and troubleshooting notes.
- Fixed root profile selection for current Nix installations while retaining fallback support for the legacy root profile path.
- Honoured XDG state-directory profile locations for user installs.
- Added a NixOS module that exposes `programs.aqua.enable` and installs Aqua through `environment.systemPackages`.
- Added package store-path and closure-size commands, profile closure diffs, and age-based profile-history pruning.
- Added bare-name support for `aqua run`, garbage-collection previews, store-optimisation confirmation, and upgrade previews where supported by the installed Nix version.
- Added root-profile and XDG path tests and expanded shell completion entries.
- Expanded NixOS CI coverage with Go race tests and static analysis.

## Aqua for NixOS 0.1.0 (initial edition)

- Added a standalone NixOS edition under `nixos/`, separate from the Debian/APT implementation.
- Added a Nix flake package for x86_64-linux, aarch64-linux, and armv7l-linux.
- Added familiar Aqua package commands backed by Nix profiles: install, remove, reinstall, search, info, list, update, upgrade, rollback, and history.
- Added NixOS utilities for system generations, `nixos-rebuild`, temporary shells, one-shot app execution, builds, store optimisation, and garbage collection.
- Added the Aqua theme names and terminal styling for the NixOS CLI, plus diagnostics and shell completions.
- Added an independent NixOS installation and usage guide.
- Added Go tests for installable parsing, argument validation, and theme availability.

## Debian edition 0.6.1

### 0.6.1

- Removed non-English interface text and standardized all user-facing output in English.
- Updated product attribution for Percent Linux and IrahaX.
- Refined package metadata, documentation, help output, and release packaging.
- Updated automated attribution checks and retained terminal-input safety tests.
- Hardened terminal sanitization against carriage-return and bidirectional text controls.
- Rejected terminal-control characters in package and query arguments.
- Renamed the Debian binary package to `aqua-pm` and refreshed package metadata.
- Added an OpenPGP detached-signature workflow for release checksums.

## 0.5.0

- Hardened user preference handling: privileged Aqua runs may read a caller's theme but never write into that user's home; theme changes must run unprivileged.
- Added `LC_ALL=C` for machine-parsed package previews and status handling.
- Sanitized terminal control characters from package metadata displayed by Aqua.
- Added package download, policy, dependency, reverse-dependency, hold/unhold, dependency check, package verification, security review, and transaction history commands.
- Added installed/upgradable/manual/held package list filters.
- Expanded `doctor` with distribution and dpkg architecture detection; sudo is optional when already root.
- Made Debian package architecture selection dynamic for supported Go/Debian architecture mappings.
- Added race-test and vet targets and reproducible build flags.
- Added Bash, Zsh, and Fish completions plus a `man aqua` manual page.
- Fixed TTY detection so character devices such as `/dev/null` are not mistaken for interactive terminals; non-interactive package mutations are refused.

## Security and maintenance notes

Aqua does not sandbox package maintainer scripts. Repository signatures and package authentication remain the responsibility of the host distribution's APT configuration. The security command is a focused configuration check and must not be interpreted as a full security certification.
