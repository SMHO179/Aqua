<p align="center">
  <img src="assets/munchy-nix.webp" alt="Munchy holding the official Nix snowflake logo with both paws" width="280">
</p>

<p align="center"><sub>Nix snowflake artwork by Simon Frankau and Tim Cuthbertson · <a href="https://github.com/NixOS/nixos-artwork/blob/master/logo/nix-snowflake-colours.svg">NixOS artwork source</a> · <a href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a>. Adapted for this Munchy illustration.</sub></p>

<h1 align="center">Aqua for NixOS</h1>

<p align="center">
  <strong>Same Aqua. Native Nix.</strong><br>
  A familiar package-manager experience for NixOS, with Munchy, Aqua themes, and Nix-native profiles.
</p>

<p align="center">
  <a href="https://github.com/irahax/Aqua/actions/workflows/nixos.yml"><img src="https://github.com/irahax/Aqua/actions/workflows/nixos.yml/badge.svg" alt="NixOS CI"></a>
  <img src="https://img.shields.io/badge/Aqua%20NixOS-0.1.1-2563eb?style=flat-square" alt="Aqua NixOS 0.1.1">
  <img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go">
  <a href="../LICENSE"><img src="https://img.shields.io/badge/license-MIT-15803d?style=flat-square" alt="MIT License"></a>
</p>

<p align="center">
  <a href="#quick-install">Install</a> ·
  <a href="#everyday-commands">Commands</a> ·
  <a href="#nixos-integration">NixOS module</a> ·
  <a href="#themes">Themes</a> ·
  <a href="#safety-and-profiles">Safety</a> ·
  <a href="#development">Development</a>
</p>

---

## What is Aqua for NixOS?

Aqua for NixOS is the Nix-powered edition of **Aqua Package Manager** by **IrahaX**. It keeps Aqua's recognizable terminal presentation and command style while delegating package work to Nix.

The goal is simple: use familiar commands without needing to remember every Nix profile option.

```sh
sudo aqua install htop
aqua search firefox
aqua list
sudo aqua remove htop
```

This edition is maintained separately from Aqua's Debian/APT backend. It does not install APT, emulate dpkg, create a second package database, or rewrite your NixOS configuration behind your back.

## Quick install

### 1. Install Aqua

On NixOS with Nix flakes available, run this single command:

```sh
sudo nix --extra-experimental-features "nix-command flakes" run \
  'github:irahax/Aqua?dir=nixos#default' -- self-install
```

Aqua is built from the repository's Nix flake and installed into the active **root Nix profile**. The installer detects the profile format and chooses the matching Nix profile tool.

For a user-only installation, run the same command without `sudo`:

```sh
nix --extra-experimental-features "nix-command flakes" run \
  'github:irahax/Aqua?dir=nixos#default' -- self-install
```

### 2. Install your first package

```sh
sudo aqua install htop
```

Or install into your own profile:

```sh
aqua install ripgrep
```

### 3. Check Aqua

```sh
aqua version
aqua doctor
aqua help
```

> **Profile scope matters:** `sudo aqua install htop` installs into root's Nix profile. It does not silently edit `environment.systemPackages` and does not make that package available in every user's profile. Use the NixOS module below when you want Aqua itself declared in the system configuration.

## Everyday commands

| Command | What it does |
|---|---|
| `aqua install htop` | Install a package from Nixpkgs |
| `aqua install nixpkgs#python3Packages.requests` | Install a fully-qualified Nix installable |
| `aqua remove htop` | Remove a package from the active profile |
| `aqua reinstall htop` | Rebuild and re-add a package to the active profile |
| `aqua search firefox` | Search Nixpkgs |
| `aqua info firefox` | Show matching package information |
| `aqua list` | List packages in the active profile |
| `aqua update` | Refresh Nix package metadata |
| `aqua upgrade` | Upgrade profile entries that use an unlocked flake reference |
| `aqua rollback` | Roll the active profile back one generation |
| `aqua history` | Show profile generations |
| `aqua profile diff` | Compare the closures of adjacent profile generations |
| `aqua profile prune` | Preview and remove profile generations older than 30 days |
| `aqua clean` | Preview, then collect unreachable Nix store paths |
| `aqua optimise` | Optimise the Nix store by hard-linking identical files |
| `aqua path htop` | Resolve a package and print its store path |
| `aqua size htop` | Show the package's store closure size |

Aqua accepts bare Nixpkgs package names for common actions. You can also pass a qualified flake reference when you need a package outside the default Nixpkgs namespace.

### Temporary tools and builds

Use a package without adding it to a profile:

```sh
aqua run hello
aqua run nixpkgs#hello
```

Open a temporary shell with tools:

```sh
aqua shell curl jq git
```

Build a flake output:

```sh
aqua build .#my-package
```

These commands use Nix directly; Aqua does not copy package contents into a separate directory.

## NixOS integration

Aqua also provides a NixOS module for users who prefer to declare Aqua in their system configuration.

Add the flake input:

```nix
{
  inputs.aqua.url = "github:irahax/Aqua?dir=nixos";
}
```

Then add the module and enable it in your NixOS configuration:

```nix
{ inputs, ... }:

{
  imports = [
    inputs.aqua.nixosModules.default
  ];

  programs.aqua.enable = true;
}
```

Rebuild your system:

```sh
sudo nixos-rebuild switch --flake /etc/nixos#your-hostname
```

The module adds Aqua to `environment.systemPackages`. It installs Aqua itself declaratively; package commands such as `aqua install htop` still manage the selected Nix profile and do not rewrite your system flake.

To use a different Aqua build, override the package option:

```nix
{ inputs, ... }:

{
  imports = [ inputs.aqua.nixosModules.default ];

  programs.aqua = {
    enable = true;
    package = inputs.aqua.packages.x86_64-linux.default;
  };
}
```

Replace `x86_64-linux` with the system architecture of your NixOS host.

## Profile behavior

Aqua keeps package profiles separate from the NixOS system generation.

| How you run Aqua | Default profile |
|---|---|
| `aqua install htop` | The current user's profile |
| `sudo aqua install htop` | Root's profile |
| `AQUA_PROFILE=/path/to/profile aqua install htop` | The explicitly selected profile |

Aqua understands the modern `manifest.json` profile format and the legacy `manifest.nix` format. On current Nix installations it uses the root profile under `$NIX_STATE_DIR/profiles/per-user/root/profile`; it can fall back to the older `$NIX_STATE_DIR/profiles/default` path when that is the existing profile.

The default user profile uses `~/.nix-profile`. When `XDG_STATE_HOME` is set, Aqua uses the corresponding `$XDG_STATE_HOME/nix/profiles/profile` location.

Set a custom profile when needed:

```sh
AQUA_PROFILE="$HOME/.local/state/nix/profiles/aqua" aqua install ripgrep
```

Aqua profile rollback only changes the selected package profile. It does **not** roll back the NixOS operating system.

### Upgrading packages

`aqua upgrade` asks Nix to upgrade packages from their recorded original flake references. For upgrades to follow newer Nixpkgs revisions, packages must have been installed from an **unlocked** reference such as `nixpkgs#htop`. A package installed from a fixed commit or locked reference stays pinned to that revision.

Aqua uses Nix's upgrade preview when the installed Nix version supports it. On earlier versions it clearly reports that a preview is unavailable and still asks before changing the profile.

### Profile history and cleanup

```sh
aqua history
aqua profile diff
aqua profile prune 30d
```

Profile pruning removes old profile generations and therefore removes those profile rollback points. Aqua runs a dry-run first and asks for confirmation.

```sh
aqua clean --dry-run
sudo aqua clean
sudo aqua optimise
```

Store garbage collection removes paths that are no longer reachable from GC roots. It does not delete old NixOS system generations automatically. Profile pruning and store garbage collection are separate operations.

## NixOS system generations

Use the explicit `system` namespace for operating-system actions:

| Command | Behavior |
|---|---|
| `sudo aqua system dry-build` | Build the current system configuration without activating it |
| `sudo aqua system test` | Build and activate for the current session |
| `sudo aqua system switch` | Build and activate the configuration |
| `sudo aqua system boot` | Build and select the next boot generation |
| `sudo aqua system rollback` | Switch to the previous system generation |
| `aqua generations` | List NixOS system generations |

Aqua delegates these operations to `nixos-rebuild`. It does not edit `configuration.nix`, `flake.nix`, bootloader settings, Nix daemon configuration, substituters, or trusted-user settings.

## Themes

The NixOS edition keeps Aqua's six theme names:

| Theme | Style |
|---|---|
| `ocean` | Cyan and blue |
| `sakura` | Pink and rose |
| `sunset` | Orange and warm gold |
| `forest` | Green and emerald |
| `lavender` | Violet and lilac |
| `mono` | Grayscale |

```sh
aqua theme list
aqua theme set ocean
aqua theme set forest
```

Theme preferences are stored at `~/.config/aqua/config.json`, or under `$XDG_CONFIG_HOME/aqua/config.json`. Run theme commands as your normal user; avoid using `sudo` for personal theme settings.

## Shell completions

Aqua can print completion definitions for Bash, Zsh, and Fish:

```sh
aqua completion bash
aqua completion zsh
aqua completion fish
```

Save the output in the relevant shell's completion directory or source it from your shell configuration.

## Safety and profiles

- Profile-changing commands require an interactive confirmation.
- Package names are validated and passed as process arguments; Aqua does not build shell command strings.
- Package installs use the host's Nix configuration and trust settings.
- Aqua does not disable sandboxing, signature verification, trusted substituters, or daemon security.
- `aqua clean` previews garbage collection and does not delete old system generations.
- `aqua profile prune` is different: it removes old generations from the selected Aqua package profile and can remove its rollback points.
- `aqua system switch`, `boot`, `test`, and `rollback` are system actions and require root.

Nix package builds and package-provided install hooks execute according to the host's Nix trust and build model. Aqua is a frontend, not a sandbox around package build scripts.

## Requirements and supported platforms

- NixOS on Linux.
- Nix CLI with the `nix-command` and `flakes` experimental features available.
- `nixos-rebuild` for system-generation commands.
- An interactive terminal for profile and system-changing actions.

The flake currently declares:

- `x86_64-linux`
- `aarch64-linux`
- `armv7l-linux`

Actual build availability depends on the selected Nixpkgs revision and the platform supported by the host. This edition is intended for NixOS; it is not the Debian/APT edition and is not advertised as a general-purpose Nix frontend for every Linux distribution.

## Development

Clone the repository and work from the NixOS edition directory:

```sh
cd nixos

go test ./...
go test -race ./...
go vet ./...
go build -o aqua .

nix flake check .
nix build .#default
./result/bin/aqua version
```

The Nix flake builds the Go program, runs its tests and vet checks, and exports both the package and NixOS module. GitHub Actions runs the flake checks, builds the package, and smoke-tests the CLI on every relevant change.

## Current scope

Aqua for NixOS 0.1.1 is a terminal package-management frontend. It does not currently include a graphical package browser, a GUI settings application, a private package repository, automatic editing of NixOS configuration, or automatic migration of packages from other profiles.

Report bugs and compatibility findings at [GitHub Issues](https://github.com/irahax/Aqua/issues). Include the Aqua version, Nix version, NixOS version, exact command, and relevant error output. Remove private paths or personal data before posting logs.

## Uninstall

Remove Aqua from the same profile where it was installed:

```sh
sudo aqua remove aqua-nixos
```

For a user-profile installation, omit `sudo`.

If Aqua was installed through `programs.aqua.enable = true;`, remove the module import or disable that option in your NixOS configuration, then rebuild.

---

<p align="center">
  <strong>Part of Aqua Package Manager, by IrahaX.</strong><br>
  Same Aqua. Different backend.
</p>


## Troubleshooting

### 1. Command not found

If the `aqua` command is not available after installation, verify that the package is installed and that its binary directory is included in your `PATH`.

```bash
command -v aqua
```

### 2. Check the installed version

To verify which version is currently available:

```bash
aqua version
```

### 3. Check command availability

Display the available Aqua commands and their usage:

```bash
aqua help
```

### 4. NixOS configuration changes

If Aqua is managed through a NixOS configuration, rebuild the system after changing the relevant configuration:

```bash
sudo nixos-rebuild switch --flake /etc/nixos#your-hostname
```

### 5. Reporting a problem

If the issue persists, open a GitHub issue and include:

- Aqua version
- NixOS version
- Installation method
- Exact command executed
- Complete error message
- Relevant configuration details (without secrets)
