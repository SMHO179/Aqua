# Aqua 0.6.1 Command Reference

<p><img src="../assets/icons/terminal.svg" width="56" alt="Aqua command reference"></p>

This reference follows the command dispatcher in the Aqua 0.6.1 source. Package names and queries below are examples; replace them with a package available from your configured repositories.

Run <code>aqua</code> or <code>aqua help</code> to open the built-in terminal guide. <code>aqua version</code> displays the installed version.

## Package operations

| Command | What it does |
|---|---|
| <code>aqua install htop</code> | Install one or more packages |
| <code>aqua remove htop</code> | Remove a package while retaining package-managed configuration |
| <code>aqua purge htop</code> | Remove a package and its package-managed configuration |
| <code>aqua download htop</code> | Download a package archive without installing it |
| <code>aqua search terminal</code> | Search package names and descriptions |
| <code>aqua info htop</code> | Show package metadata |
| <code>aqua policy htop</code> | Inspect candidate versions and package origins |
| <code>aqua depends htop</code> | Show package dependencies |
| <code>aqua rdepends htop</code> | Show reverse dependencies |

Several package names can be supplied to install, remove, purge, download, hold, and unhold:

~~~sh
aqua install curl jq htop
aqua download curl jq
~~~

## Package lists and marks

~~~sh
aqua list
aqua list --installed
aqua list --upgradable
aqua list --manual
aqua list --held

aqua hold package-name
aqua unhold package-name
~~~

- No filter or <code>--installed</code> displays installed packages.
- <code>--upgradable</code> lists packages with available upgrades.
- <code>--manual</code> lists manually installed packages.
- <code>--held</code> lists packages marked as held by APT.
- <code>hold</code> asks APT to hold selected packages.
- <code>unhold</code> removes the hold mark.

Hold and unhold require an interactive confirmation. A hold may prevent a package from receiving normal upgrades; review holds periodically.

## System maintenance

| Command | What it does |
|---|---|
| <code>aqua update</code> | Refresh configured APT package indexes |
| <code>aqua upgrade</code> | Upgrade installed packages |
| <code>aqua full-upgrade</code> | Full upgrade; APT may add or remove packages |
| <code>aqua dist-upgrade</code> | Alias for <code>full-upgrade</code> |
| <code>aqua autoremove</code> | Remove automatically installed packages no longer required |
| <code>aqua clean</code> | Clear downloaded package archives |
| <code>aqua check</code> | Check dependency consistency with apt-get |
| <code>aqua verify</code> | Run dpkg audit and installed-file verification |

For upgrades, review the simulated APT plan before confirming. A full upgrade may remove packages if APT determines that is necessary to resolve the requested dependency changes.

## Repositories

~~~sh
aqua repos
aqua repos --all
aqua repositories
~~~

- <code>repos</code> displays active APT sources detected from standard source files.
- <code>repos --all</code> also includes disabled entries.
- <code>repositories</code> is an alias for <code>repos</code>.

The repository viewer is read-only. It does not add, edit, enable, disable, or remove software sources.

## Security review

~~~sh
aqua security
~~~

The security command reviews selected APT configuration values and source-level options associated with unauthenticated or insecure repositories. It is a focused configuration check, not a full system security audit. It does not automatically repair the configuration.

## Package history

~~~sh
aqua history
aqua history 25
~~~

The default is the 10 most recent transactions. An optional count must be between 1 and 100.

Aqua 0.6.1 reads the current <code>/var/log/apt/history.log</code>. Rotated or compressed history logs are not included.

## Download profile

~~~sh
aqua speed
aqua speed status
aqua speed test
aqua speed apply
aqua speed reset
~~~

| Subcommand | Behavior |
|---|---|
| No argument or <code>status</code> | Display selected APT download settings |
| <code>test</code> | Measure latency to repository endpoints |
| <code>apply</code> | Offer Aqua's optional APT profile |
| <code>reset</code> | Remove the profile file if it is marked as Aqua-managed |

The profile disables translated package-description index downloads and configures three APT retries. It does not make the internet connection faster, alter .deb payloads, or weaken repository signature verification. See [Configuration](CONFIGURATION.md).

## Themes and terminal utilities

~~~sh
aqua theme
aqua theme list
aqua theme set ocean
aqua theme set sakura
aqua theme set sunset
aqua theme set forest
aqua theme set lavender
aqua theme set mono

aqua art
aqua art all
aqua ascii
aqua demo
~~~

Theme names:

| Theme | Description |
|---|---|
| <code>ocean</code> | Percent Linux blues, cyan, and ice |
| <code>sakura</code> | Soft pink, rose, and lavender |
| <code>sunset</code> | Warm orange, coral, and gold |
| <code>forest</code> | Emerald, mint, and leafy green |
| <code>lavender</code> | Violet, periwinkle, and lilac |
| <code>mono</code> | Clean grayscale with a small accent |

<code>themes</code> is an alias for <code>theme</code>. <code>ascii</code> is an alias for <code>art</code>. The optional <code>all</code> argument displays the art collection. Run theme changes as your normal user, **without sudo**, so the preference remains owned by your account.

## Diagnostics and general commands

~~~sh
aqua doctor
aqua version
aqua help
~~~

- <code>doctor</code> checks the availability of required package tools and reports the OS, runtime architecture, dpkg architecture, and discovered repository count.
- <code>version</code> prints the installed Aqua version.
- <code>help</code> prints the command guide.
- <code>demo</code> previews the animated Munch Bar.

## Safety behavior

### Operations with an APT simulation and interactive confirmation

- Install
- Remove
- Purge
- Upgrade
- Full upgrade
- Autoremove

Aqua asks APT to simulate the requested operation first, displays the proposed changes, then asks for confirmation before starting the real operation.

### Operations with confirmation but no APT simulation

- Hold
- Unhold
- Apply download profile
- Reset download profile

### Non-interactive behavior

Aqua refuses package-changing operations when standard input is not an interactive terminal. Do not pipe an automatic “yes” into Aqua to bypass this safeguard.

Aqua rejects package arguments beginning with <code>-</code> and unsafe control characters. APT repository authentication remains enabled and controlled by the host system. See the [Security model](SECURITY.md) for the limits of these protections.
