# <img src="../assets/icons/tools.svg" width="28" alt=""> Configuration

Aqua 0.6.1 keeps configuration intentionally small. It does not maintain a separate package database or take ownership of the system's APT repository configuration.

## User theme preference

Aqua stores one user preference: the selected terminal theme.

Default path on Linux:

```text
~/.config/aqua/config.json
```

If `XDG_CONFIG_HOME` is set, Aqua uses:

```text
$XDG_CONFIG_HOME/aqua/config.json
```

Example:

```json
{
  "theme": "ocean"
}
```

The configuration directory is created with user-only permissions and the file is written with restrictive permissions. Aqua creates the default configuration on first run.

### Choose a theme

```sh
aqua theme list
aqua theme set ocean
```

Available names:

| Theme | Palette description |
|---|---|
| `ocean` | Percent Linux blues, cyan, and ice |
| `sakura` | Soft pink, rose, and lavender |
| `sunset` | Warm orange, coral, and gold |
| `forest` | Emerald, mint, and leafy green |
| `lavender` | Violet, periwinkle, and lilac |
| `mono` | Grayscale with a small accent |

Run theme commands as your normal user. If Aqua is invoked with sudo, it can read the invoking user's preference, but it refuses to write into that user's home directory as root. Use `aqua theme set NAME` without sudo.

To reset the preference manually, remove `~/.config/aqua/config.json` (or the equivalent path under `XDG_CONFIG_HOME`). The next run uses the default `ocean` theme.

## Optional APT download profile

Aqua's optional speed profile manages exactly one APT configuration file:

```text
/etc/apt/apt.conf.d/90aqua-performance
```

Apply it:

```sh
aqua speed status
aqua speed test
aqua speed apply
```

After confirmation, Aqua writes:

```text
// Managed by Aqua. Remove this file with: aqua speed reset
Acquire::Languages "none";
Acquire::Retries "3";
```

The profile skips translated package-description indexes and configures three APT retries. It does not increase network throughput or alter downloaded .deb files.

Remove only Aqua's managed profile:

```sh
aqua speed reset
```

Aqua refuses to overwrite or remove a file at that path unless it recognizes the marker saying the file is managed by Aqua. Other APT configuration files are left untouched.

## APT repositories

Aqua 0.6.1 reads the host's existing source definitions. It understands:

- `/etc/apt/sources.list`
- `/etc/apt/sources.list.d/*.list`
- `/etc/apt/sources.list.d/*.sources` (Deb822 format)

Inspect them with:

```sh
aqua repos
aqua repos --all
```

The command is read-only. Aqua does not add, edit, enable, disable, or remove repositories and does not manage repository signing keys.

## What Aqua does not configure

Aqua 0.6.1 has no general YAML/TOML settings file, no per-project configuration, and no Aqua-specific repository configuration. APT sources, credentials, proxy settings, and repository keys remain under the control of the host distribution.
