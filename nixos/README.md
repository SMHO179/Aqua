# Aqua for NixOS

**The familiar Aqua workflow, powered by Nix.** This is a separate NixOS edition with the Aqua terminal style, Munchy banner, and the same six theme names as the Debian edition. The package backends remain independent.

> **Version:** 0.1.0 — initial implementation. Go tests and host-independent build checks pass; Nix flake evaluation and real NixOS profile operations still require validation on NixOS hosts.

## Install with one command

For a system-wide installation:

```sh
sudo nix --extra-experimental-features "nix-command flakes" run \
  'github:irahax/Aqua?dir=nixos#default' -- self-install
```

The command builds Aqua from this repository's flake and adds the executable to the selected Nix profile. The installer detects a legacy `manifest.nix` profile versus a modern `manifest.json` profile, then uses the matching profile tool. It does not edit `/etc/nixos/configuration.nix`, a system flake, bootloader settings, or Nix daemon configuration.

To install into your user profile instead, omit `sudo`:

```sh
nix --extra-experimental-features "nix-command flakes" run \
  'github:irahax/Aqua?dir=nixos#default' -- self-install
```

## Familiar commands

```sh
sudo aqua install htop
aqua search firefox
aqua info htop
aqua list
sudo aqua remove htop
sudo aqua reinstall htop
sudo aqua update
sudo aqua upgrade
sudo aqua rollback
aqua history
aqua generations
sudo aqua clean
sudo aqua optimise
```

| Command | Purpose |
|---|---|
| `install`, `add` | Install packages or qualified Nix installables |
| `remove`, `uninstall`, `purge` | Remove profile entries; purge is an alias because Nix does not manage application data |
| `reinstall` | Replace matching profile entries |
| `search`, `info` | Search and inspect Nixpkgs |
| `list` | List the active profile |
| `update`, `upgrade` | Refresh package metadata and upgrade profile packages |
| `rollback`, `history` | Inspect or revert profile generations |
| `generations`, `system rollback` | Inspect or roll back NixOS system generations |
| `clean`, `gc`, `optimise` | Collect unreachable store paths or optimise the store |
| `run`, `shell`, `build` | Use Nix run, shell, and build workflows |
| `system switch`, `boot`, `test`, `dry-build` | Delegate to `nixos-rebuild` |
| `theme`, `doctor`, `profile`, `completion` | Aqua appearance, diagnostics, profile info, and shell completions |

Examples:

```sh
sudo aqua install nixpkgs#python3Packages.requests
aqua run nixpkgs#hello
aqua shell nixpkgs#curl nixpkgs#jq
aqua build .#my-package
sudo aqua system dry-build
sudo aqua system switch
aqua theme set forest
aqua doctor
```

Run `aqua help` for the built-in reference.

## Profile behavior

- With `sudo`, Aqua targets `/nix/var/nix/profiles/default`.
- Without `sudo`, Aqua targets the current user's `~/.nix-profile`.
- Set `AQUA_PROFILE=/path/to/profile` to select another profile.
- Profile rollback affects only the selected Aqua package profile. It does not roll back the operating system.
- `aqua system ...` uses `nixos-rebuild` for whole-system generations.

The default workflow is intentionally convenient and imperative. Aqua does not silently rewrite NixOS configuration. For declarative system packages, continue to manage `environment.systemPackages` in your NixOS module or flake, then activate it with `sudo aqua system switch`.

## Safety

Package/profile changes, profile rollback, garbage collection, and system activation require an interactive confirmation. Aqua validates package arguments and passes them as process arguments rather than invoking a shell. It does not disable sandboxing, signature checks, substituter trust, or daemon security settings. Garbage collection uses `nix store gc` and does not automatically delete old system generations. Review the NixOS and Nix security documentation before changing system configuration or trusted-user settings.

## Requirements and platforms

- NixOS on Linux, with Nix CLI and the `nix-command` and `flakes` features available.
- `nixos-rebuild` for system-generation commands.
- A terminal for profile and system-changing actions.

The flake declares `x86_64-linux`, `aarch64-linux`, and `armv7l-linux`. Actual support depends on the selected Nixpkgs revision and the host's supported platform.

## Development

```sh
nix build .#default
./result/bin/aqua doctor

go test ./...
go test -race ./...
go vet ./...
go build -o aqua .
```

The initial implementation was checked with Go tests, vet, and a local Go build. A NixOS host is still needed to validate flake builds and profile behavior across real Nix installations.

## Themes

The NixOS edition includes the Aqua theme names: `ocean`, `sakura`, `sunset`, `forest`, `lavender`, and `mono`. User preferences are stored at `~/.config/aqua/config.json` (or under `$XDG_CONFIG_HOME`). Run `aqua theme set` without `sudo` to change your own theme.

## Uninstall

Remove Aqua from the same profile where it was installed:

```sh
sudo aqua remove aqua-nixos
```

For a user profile, omit `sudo`.

---

Part of **Aqua Package Manager**, by IrahaX. Same Aqua, different backend.
