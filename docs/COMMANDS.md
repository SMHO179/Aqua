# Aqua 0.6.1 Command Reference

This reference lists the commands implemented in the 0.6.1 source. Package names and queries are examples; replace them with the package you need.

Run `aqua help` for the built-in terminal guide.

## Package operations

| Command | Purpose |
|---|---|
| `aqua install htop` | Install a package |
| `aqua remove htop` | Remove a package while retaining package-managed configuration |
| `aqua purge htop` | Remove a package and its package-managed configuration |
| `aqua download htop` | Download a package archive without installing it |
| `aqua search terminal` | Search package names and descriptions |
| `aqua info htop` | Show package metadata |
| `aqua policy htop` | Show candidate versions and package origins |
| `aqua depends htop` | Show package dependencies |
| `aqua rdepends htop` | Show reverse dependencies |

## Package lists and marks

```sh
aqua list
aqua list --installed
aqua list --upgradable
aqua list --manual
aqua list --held

aqua hold package-name
aqua unhold package-name
```

`hold` prevents selected packages from being upgraded by APT. `unhold` removes that mark.

## System maintenance

| Command | Purpose |
|---|---|
| `aqua update` | Refresh configured APT package indexes |
| `aqua upgrade` | Upgrade installed packages |
| `aqua full-upgrade` | Full upgrade; APT may add or remove packages |
| `aqua dist-upgrade` | Alias for `full-upgrade` |
| `aqua autoremove` | Remove automatically installed packages no longer required |
| `aqua clean` | Clear downloaded package archives |
| `aqua check` | Check dependency consistency with apt-get |
| `aqua verify` | Run dpkg audit and installed-file verification |

## Security, history, and software sources

```sh
aqua security
aqua history
aqua history 20
aqua repos
aqua repos --all
```

- `security` reviews selected insecure APT overrides and source options. It is not a full security scanner.
- `history` reads the current `/var/log/apt/history.log`. Rotated/compressed history files are not included in 0.6.1.
- `repos` lists detected software sources; `--all` includes disabled entries.

## Download profile

```sh
aqua speed
aqua speed status
aqua speed test
aqua speed apply
aqua speed reset
``

- `status` displays selected APT download settings.
- `test` measures repository endpoint latency.
- `apply` offers an optional Aqua-managed APT profile that skips translated package-description indexes and sets retry behavior.
- `reset` removes only the Aqua-managed profile file.

The profile does not make the internet connection faster, alter package payloads, or weaken repository signature verification.

## Appearance and built-in utilities

```sh
aqua theme list
aqua theme set ocean
aqua theme set sakura
aqua theme set sunset
aqua theme set forest
aqua theme set lavender
aqua theme set mono

aqua art
aqua art all
aqua demo
aqua doctor
aqua version
aqua help
```

Theme names: `ocean`, `sakura`, `sunset`, `forest`, `lavender`, and `mono`.

Run `aqua theme set NAME` as your normal user, **without** `sudo`, so the preference remains owned by your account.

## Safety behavior

- Install, remove, purge, upgrade, full-upgrade, and autoremove show an APT simulation and require interactive confirmation.
- Hold and unhold require confirmation.
- Package mutations are refused when standard input is not an interactive terminal.
- Aqua rejects package arguments beginning with `-` and unsafe control characters.
- APT repository authentication remains enabled and controlled by the host system.
