# <img src="../assets/icons/package.svg" width="28" alt=""> Practical Workflows

This guide gives repeatable ways to use Aqua 0.6.1 for common package-management tasks. Review each proposed system change before confirming it.

## First run

```sh
aqua version
aqua doctor
aqua theme list
```

Choose a theme as your regular user:

```sh
aqua theme set ocean
```

## Find a package before installing it

```sh
aqua search image viewer
aqua info feh
aqua policy feh
aqua depends feh
```

Use the package name that matches the package you intend to install. Package names and availability can differ between distributions and repository configurations.

## Install one or more packages

```sh
aqua install htop
```

Aqua displays APT's simulated plan and asks for interactive confirmation before making the change. Check the package names, additional dependencies, removals, and disk-space summary before answering.

Install multiple packages:

```sh
aqua install htop curl jq
```

## Review the system before an upgrade

```sh
aqua update
aqua list --upgradable
aqua upgrade
```

For a full upgrade, APT may install additional packages or remove packages to resolve dependency changes:

```sh
aqua full-upgrade
```

Read the simulated plan carefully. Do not confirm an unexpected removal list.

## Hold a package temporarily

```sh
aqua hold package-name
aqua list --held
aqua unhold package-name
```

Hold and unhold require a confirmation. A hold can prevent normal upgrades of that package; remember to review and remove holds when they are no longer needed.

## Inspect configured repositories

```sh
aqua repos
aqua repos --all
```

The first command shows active sources. The second includes disabled entries. Both are read-only.

## Check selected package trust settings

```sh
aqua security
```

This checks selected APT options and source-level trust overrides. It is not a complete security audit and does not repair repository configuration.

## Review package transactions

```sh
aqua history
aqua history 25
```

The optional count must be between 1 and 100. Version 0.6.1 reads the current `/var/log/apt/history.log`; rotated and compressed logs are not included.

## Diagnose dependency or package file issues

```sh
aqua check
aqua verify
aqua doctor
```

- `check` asks APT to check dependency consistency.
- `verify` runs dpkg audit and installed-file verification.
- `doctor` reports required tools, OS identity, architecture, and repository counts.

These commands report information; they do not automatically repair the system.

## Reduce package-index translation downloads

```sh
aqua speed status
aqua speed test
aqua speed apply
```

The optional profile skips translated package-description indexes and configures APT retries. It does not speed up the network connection or change downloaded package contents.

To remove Aqua's own profile later:

```sh
aqua speed reset
```

## Remove Aqua

Use the system package manager rather than deleting the executable manually:

```sh
sudo apt remove aqua-pm
```

This removes the Aqua package. APT and dpkg remain installed and continue managing the rest of the system.

## When something fails

Capture these details for a support report:

```sh
aqua version
aqua doctor
cat /etc/os-release
dpkg --print-architecture
```

Also include the exact Aqua command and complete error output. Remove personal data, repository credentials, access tokens, and private URLs before sharing logs.
