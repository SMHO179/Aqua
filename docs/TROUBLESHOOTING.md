# <img src="../assets/icons/faq.svg" width="32" alt=""> Troubleshooting

Start with the exact error message. Do not work around package-manager errors by disabling signatures, allowing unauthenticated packages, or mixing package systems.

## 1. Collect basic diagnostics

Run:

```sh
aqua version
aqua doctor
cat /etc/os-release
dpkg --print-architecture
```

If Aqua itself does not start, collect the OS and architecture information first.

## 2. `aqua: command not found`

Check whether the package is installed:

```sh
dpkg -s aqua-pm
command -v aqua
```

If it is missing, download the correct local `.deb` for your architecture and install it with:

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
```

That filename is for amd64 only. See [Compatibility](COMPATIBILITY.md) for other architectures.

## 3. Package architecture mismatch

Check:

```sh
dpkg --print-architecture
dpkg-deb -f aqua-pm_0.6.1_amd64.deb Architecture
```

The published package says `amd64`. Do not force it onto arm64, armhf, i386, or another architecture. Build from source for a supported target instead.

## 4. Missing APT, dpkg, or sudo

Run:

```sh
aqua doctor
command -v apt-get apt-cache apt-mark dpkg sudo
```

APT and dpkg are required. Sudo is required for privileged operations when Aqua is not already running as root. If you are intentionally operating as root, sudo may not be required.

## 5. Operation refuses to run without a terminal

Aqua intentionally refuses package mutations when standard input is not interactive. Run package-changing commands in a real terminal session, review the simulated APT plan, and confirm only when it is correct.

Do not pipe an automatic “yes” into Aqua to bypass the confirmation.

## 6. APT reports repository or signature errors

Aqua delegates repository authentication to APT. Check the source configuration and the distribution's official repository instructions. Do not use options such as `--allow-unauthenticated`, `trusted=yes`, or insecure-repository overrides as a workaround.

Useful read-only checks:

```sh
aqua repos --all
aqua security
apt-cache policy
```

Aqua does not create or repair third-party repository signing keys.

## 7. `aqua verify` reports differences

The command runs `dpkg --audit` and `dpkg --verify`. File verification is limited to checksums recorded by installed packages. A difference may be intentional, caused by a locally modified configuration file, or indicate a package problem. Review the specific file and package before taking action.

## 8. Theme does not save

Do not run theme changes through sudo:

```sh
aqua theme list
aqua theme set ocean
```

When Aqua is run with sudo, it intentionally avoids writing to the invoking user's home directory as root.

## 9. Package history looks incomplete

Aqua 0.6.1 reads the current `/var/log/apt/history.log` only. Rotated or compressed history logs are not included in this release.

## 10. Repository listing fails

Aqua reads standard APT source definitions and related configuration. A custom distribution layout or unreadable source file may prevent a complete listing. Compare with the system's APT configuration and include the exact error in a report.

## 11. Report a bug

Open a [GitHub issue](https://github.com/irahax/Aqua/issues). Include:

- Aqua version
- Distribution name and version
- Debian architecture
- Exact command and full error output
- Whether the issue is reproducible

Remove passwords, access tokens, private repository credentials, and personal data from logs before posting. See [Security](SECURITY.md) for security-sensitive reports.
