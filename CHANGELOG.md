# Changelog

## v0.1.4

- Detect the tagged module version for `go install`, preventing false update notices and making version comparisons accurate.

## v0.1.3

- Use the README's current ASCII logo in the terminal banner.
- Show the update notice before help output when `6project` or `6project help` is run interactively.

## v0.1.2

- Simplify `6project configure`: paste the API token directly into a hidden prompt, with no temporary token file required.

## v0.1.1

- Run CI tests natively on Linux and Windows and cross-compile both macOS architectures on Linux, avoiding dependence on the GitHub macOS runner queue.

## v0.1.0

- Initial cross-platform 6Project API client for Linux, Windows, and macOS.
- Username-bound API-key setup, account/tunnel/VPN/BGP/rDNS operations, and VPN configuration link output.
- Routed /48 nameserver delegation commands for active 6Project pool-owned prefixes, with scoped API checks and confirmation.
- Cross-platform one-line installation through `go install` and release binaries for users without Go.
- Scoped destructive-operation confirmation, request idempotency, terminal output, JSON mode, and verified self-update flow.
