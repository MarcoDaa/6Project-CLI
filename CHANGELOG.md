# Changelog

## v0.1.1

- Add a responsive Lip Gloss terminal design system with adaptive color, Unicode/ASCII fallbacks, grouped help, structured API output, and a POP-scoped network status dashboard.
- Sanitize human-readable API data to remove terminal control sequences and redact credential-shaped fields; leave JSON output unmodified.
- Add `--plain`, `--no-color`, and `--no-banner`, plus delayed spinners without artificial progress.
- Show interactive rDNS state and keep VPN configuration URLs behind the dedicated `vpn link` command in the status summary.

- Run CI tests natively on Linux and Windows and cross-compile both macOS architectures on Linux, avoiding dependence on the GitHub macOS runner queue.

## v0.1.0

- Initial cross-platform 6Project API client for Linux, Windows, and macOS.
- Username-bound API-key setup, account/tunnel/VPN/BGP/rDNS operations, and VPN configuration link output.
- Routed /48 nameserver delegation commands for active 6Project pool-owned prefixes, with scoped API checks and confirmation.
- Cross-platform one-line installation through `go install` and release binaries for users without Go.
- Scoped destructive-operation confirmation, request idempotency, terminal output, JSON mode, and verified self-update flow.
