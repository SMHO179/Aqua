# <img src="../assets/icons/info.svg" width="28" alt=""> Architecture

Aqua 0.6.1 is a Go command-line application that presents a terminal interface over the package tools supplied by the host distribution.

## Design goals

1. Reuse APT and dpkg instead of building a competing package database.
2. Keep package operations visible and reviewable.
3. Avoid composing package arguments into shell command strings.
4. Keep repository authentication with APT.
5. Keep user preferences separate from privileged system configuration.

## Runtime flow

```text
User
 |
 v
Aqua CLI and terminal presentation
 |
 +-- package actions --------> apt-get / apt-cache / apt / apt-mark
 |
 +-- installed package state -> dpkg
 |
 +-- repository inspection ---> read existing APT source files
 |
 +-- security review ---------> apt-config + source options
 |
 +-- user theme --------------> XDG user config directory
 |
 +-- optional speed profile --> /etc/apt/apt.conf.d/90aqua-performance
```

Aqua starts by initializing the user's theme configuration, then dispatches the requested command. Package operations call native package tools. APT resolves dependencies, authenticates repositories, fetches packages, and performs package operations; dpkg maintains installed package state.

## External tools

| Tool | Purpose in Aqua |
|---|---|
| `apt-get` | Package operations, downloads, update, upgrade, and dependency checks |
| `apt` | Installed and upgradable package listings |
| `apt-cache` | Search, show, policy, dependency, and reverse-dependency data |
| `apt-mark` | Hold/unhold and manual/held package lists |
| `apt-config` | Read APT configuration values for diagnostics and security review |
| `dpkg` | Architecture, package database audit, and installed-file verification |
| `sudo` | Privileged execution for a normal user; unnecessary when already root |

Use `aqua doctor` to check the required package tools and report the current operating system and architectures.

## Repository reader

The repository inspector is a read-only parser. It understands classic one-line `.list` entries and Deb822 `.sources` stanzas. It reports source URI, suite, component, enabled state, signing-key reference, and selected trust overrides.

It does not modify repository files. APT remains responsible for interpreting and authenticating the actual repositories.

## Package operation safeguards

For install, remove, purge, upgrade, full-upgrade, and autoremove, Aqua asks APT for a simulated plan before the real operation and requires an interactive confirmation. Hold and unhold operations also require interactive confirmation.

Aqua refuses package-changing operations when standard input is not a terminal. Package arguments are passed as process arguments, not interpolated into shell command strings. Unsafe argument forms are rejected.

These safeguards make actions more reviewable, but do not make APT package installation a sandbox. Package maintainer scripts run with the privileges provided by the system package manager.

## Source layout

The file map below describes the Go source included in the 0.6.1 clean-source release archive. Those source files and build scripts are not currently present in the repository's `main` branch.

| File | Responsibility |
|---|---|
| `main.go` | CLI dispatch, command help, package operations, diagnostics, terminal UI |
| `config.go` | Theme definitions and per-user preference file |
| `repos.go` | Read-only APT source parsing and display |
| `security.go` | Focused APT authentication configuration review |
| `history.go` | Reads the current APT history log |
| `speed.go` | Repository latency test and optional APT download profile |
| `terminal.go` | Terminal output, width handling, and sanitization |
| `osinfo.go` | Distribution identification from OS release data |
| `main_test.go` | Automated tests |
| `package-deb.sh` | Test, build, and Debian package staging |
| `completions/` | Bash, Zsh, and Fish completion files |
| `man/aqua.1` | Manual page source |
| `assets/munchy.png` | Original Munchy mascot artwork |

## Runtime boundaries

Aqua does not ship its own dependency resolver, package database, repository transport, or cryptographic repository verifier. It relies on system APT/dpkg behavior and configuration. It does not provide automatic rollback, package snapshots, or a full host security audit in version 0.6.1.
