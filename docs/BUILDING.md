# <img src="../assets/icons/build.svg" width="32" alt=""> Build from Source

This guide describes the Aqua 0.6.1 source bundle.

## Requirements

On a Debian-family build host:

```sh
sudo apt update
sudo apt install golang-go build-essential dpkg-dev
```

Aqua's Go module declares Go 1.22 or later. Confirm your toolchain:

```sh
go version
dpkg --print-architecture
```

The runtime uses APT and dpkg. The packaging script also requires Debian packaging tools.

## Extract the source archive

Download `aqua-pm-0.6.1-clean-source.zip` from the [0.6.1 release](https://github.com/irahax/Aqua/releases/tag/v0.6.1), then:

```sh
unzip aqua-pm-0.6.1-clean-source.zip
cd aqua-pm-0.6.1
```

## Test and inspect

```sh
go test ./...
go test -race ./...
go vet ./...
```

## Build a local binary

```sh
go build -buildvcs=false -trimpath -ldflags "-s -w -X main.version=0.6.1" -o aqua .
./aqua version
./aqua help
```

## Build a Debian package for the build host

```sh
./package-deb.sh
```

The script runs tests and `go vet`, builds for the architecture reported by `dpkg --print-architecture`, and creates a local `aqua-pm_0.6.1_ARCH.deb` file.

The script contains architecture mappings for several Debian architectures. Those mappings are not equivalent to a published or independently validated binary for every architecture. Use a matching Go toolchain and test the result on the target system.

## Install the local build

```sh
sudo apt install ./aqua-pm_0.6.1_$(dpkg --print-architecture).deb
```

Use the exact filename produced by your build. Review the APT plan before confirming.

## Source layout

| Path | Purpose |
|---|---|
| `main.go` | CLI dispatch, package operations, help, diagnostics |
| `config.go` | User theme configuration |
| `repos.go` | APT source discovery |
| `security.go` | Focused APT trust configuration checks |
| `history.go` | Current APT transaction history |
| `speed.go` | Repository latency and optional APT download profile |
| `terminal.go` | Terminal output handling and sanitization |
| `osinfo.go` | Linux distribution identification |
| `completions/` | Bash, Zsh, and Fish completion definitions |
| `man/aqua.1` | Manual page |
| `package-deb.sh` | Debian package build script |
| `assets/munchy.png` | Munchy mascot artwork |

## Contribution checklist

Before submitting a change:

```sh
gofmt -w .
go test ./...
go test -race ./...
go vet ./...
```

Do not include generated binaries, local configuration, private keys, tokens, or machine-specific build output in commits. See [CONTRIBUTING.md](../CONTRIBUTING.md).
