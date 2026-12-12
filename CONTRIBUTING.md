# Contributing to Aqua

Thanks for your interest in contributing.

For Aqua 0.6.1, the Go source and build scripts are shipped in the clean-source ZIP attached to the release. The current `main` branch contains documentation, branding assets, and release metadata, but not the Go source tree. Documentation and compatibility-test contributions can target this repository directly. Before preparing a source-code pull request, open an issue so the source tree can be brought into the repository in a coordinated way.

## Before submitting changes

1. Check existing issues and discussions for related work.
2. Keep changes focused and explain the reason for them.
3. Do not include generated binaries, local build output, credentials, private keys, or personal configuration files.
4. Include or update tests when changing behavior.
5. Update documentation when commands, options, or user-visible behavior change.

## Security-sensitive changes

Changes involving package installation, privilege escalation, repository configuration, signature verification, or command execution need particular care. Explain the security implications in the pull request.

## Pull requests

Describe what changed, why it changed, how it was tested, and any known limitations. Do not claim tests passed unless they were actually run.
