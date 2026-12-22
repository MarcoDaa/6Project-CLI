<p align="center">
  <img src="6project-logo.png" alt="6Project logo" width="112">
</p>

<h1 align="center">6Project CLI</h1>
<p align="center"><strong>Your 6Project account and network controls, from the terminal.</strong></p>
<p align="center"><a href="https://6project.org">https://6project.org</a> · Linux · Windows · macOS</p>

```text
      _____ ____               _           __     _   __     __                      __
     / ___// __ \_________    (_)__  _____/ /_   / | / /__  / /__      ______  _____/ /_______
    / __ \/ /_/ / ___/ __ \  / / _ \/ ___/ __/  /  |/ / _ \/ __/ | /| / / __ \/ ___/ //_/ ___/
   / /_/ / ____/ /  / /_/ / / /  __/ /__/ /_   / /|  /  __/ /_ | |/ |/ / /_/ / /  / ,< (__  )
   \____/_/   /_/   \____/_/ /\___/\___/\__/  /_/ |_/\___/\__/ |__/|__/\____/_/  /_/|_/____/
                        /___/
```

6Project CLI is a small, cross-platform Go client for the authenticated 6Project user API. It provides readable terminal output for account, tunnel, VPN, BGP, and reverse-DNS operations, including access to the VPN configuration link returned for the signed-in account.

> Use responsibly. The CLI calls the documented 6Project API as the authenticated account. It does not bypass account permissions, POP availability, API scopes, rate limits, or provisioning checks. Routed Prefix ordering and Bring Your Space remain dashboard-only.

## Features

- Account profile, service overview, and network status.
- Tunnel state and status; create, change endpoint, and delete operations.
- VPN state and configuration link; enable and disable operations.
- BGP state, status, routes, enable/disable, and route-mode operations.
- rDNS list, add, and delete operations.
- API capabilities and controlled GlobalPing measurements/results.
- Username-bound API authentication using a token created in the user dashboard.
- Safe defaults: HTTPS-only production API, no credential forwarding on redirects, bounded response size, request timeout, and per-operation idempotency keys.
- Responsive terminal design system built with Charmbracelet Lip Gloss, with TrueColor/ANSI profile detection and an ASCII fallback.
- `NO_COLOR`, `TERM=dumb`, `6PROJECT_ASCII`, `6PROJECT_NO_BANNER`, `--plain`, `--no-color`, and `--no-banner` are supported. JSON and redirected output remain unstyled.
- Delayed spinners appear only for operations that are still running; no artificial waits or progress percentages are added.

## Install

### One-line install or upgrade

With Go 1.22 or later installed, use the same command on Linux, macOS, and Windows:

```sh
go install github.com/MarcoDaa/6Project-CLI/cmd/6project@latest
```

Go places the executable in `GOBIN` (or `GOPATH/bin`); make sure that directory is on `PATH`. This installs the latest tagged version. For users without Go, use the platform binaries below.

### Download a release

Download the binary for your operating system and architecture from [GitHub Releases](https://github.com/MarcoDaa/6Project-CLI/releases/latest) and place it in a directory on `PATH`.

| Platform | Binary name |
| --- | --- |
| Linux | `6project` |
| macOS | `6project` |
| Windows | `6project.exe` |

### Build from source

Install Go 1.22 or later, then:

```sh
git clone https://github.com/MarcoDaa/6Project-CLI.git
cd 6Project-CLI
go build -trimpath -o 6project ./cmd/6project
```

On Windows PowerShell:

```powershell
git clone https://github.com/MarcoDaa/6Project-CLI.git
Set-Location 6Project-CLI
go build -trimpath -o 6project.exe ./cmd/6project
```

The binary is self-contained; Go is only needed to build it.

## API token setup

1. Sign in to the 6Project user dashboard at <https://users.6project.org>.
2. Open **API**, create a token, and grant only the write scopes you need. Read scopes are available for account, tunnel, VPN, BGP, rDNS, status, and diagnostics.
3. Copy the token when it is shown. It cannot be displayed again. Revoke it from the dashboard if it is lost.
4. Run `6project configure` and paste the token at its hidden prompt. You do not need to create a token file, and the token is not echoed or placed in shell history.

Read the token from a protected file:

```sh
chmod 600 ./6project-token.txt
6project auth login --username YOUR_DASHBOARD_USERNAME --token-file ./6project-token.txt
rm -f ./6project-token.txt
```

Or provide it through standard input:

```sh
printf '%s\n' "$SIXPROJECT_API_TOKEN" | 6project auth login --username YOUR_DASHBOARD_USERNAME --token-stdin
```

PowerShell example:

```powershell
$tokenPath = Join-Path $env:TEMP '6project-token.txt'
$token = Read-Host 'Paste the one-time API token'
Set-Content -NoNewline -Encoding ascii $tokenPath $token
6project.exe auth login --username YOUR_DASHBOARD_USERNAME --token-file $tokenPath
Remove-Item $tokenPath
```

The CLI verifies the token and username against `/me` before saving credentials. Its config is stored under the current user's OS config directory (`0600` file and `0700` directory on Unix-like systems; under the current user profile on Windows). The token is stored locally in plaintext protected by those filesystem permissions, not in an OS keychain. Use a dedicated account token, avoid shared machines, and revoke the token from the dashboard when no longer needed.

```sh
6project auth status
6project auth logout
```

## Commands

Run `6project help` for the built-in command summary, grouped by account, network, connectivity, routing, DNS, diagnostics, and system operations.

| Command | Purpose |
| --- | --- |
| `6project profile` | Account and service overview |
| `6project status` | Public `/status` POP/services and incidents, plus your personal tunnel, BGP and VPN status |
| `6project actions` | Show actions currently enabled by account state and token scopes |
| `6project globalping create --target HOST --countries IT,DE [--limit N]` | Request a rate-limited GlobalPing measurement |
| `6project globalping get MEASUREMENT_ID` | Poll a measurement owned by the current token |
| `6project tunnel show` | Show tunnel state |
| `6project tunnel status` | Run tunnel status on the assigned POP |
| `6project tunnel create --type TYPE --endpoint ADDRESS` | Create a tunnel, subject to API scope and account checks |
| `6project tunnel endpoint --value ADDRESS` | Change an active tunnel endpoint |
| `6project tunnel delete` | Delete the active tunnel |
| `6project vpn show` | Show VPN state and available config metadata |
| `6project vpn status` | Show only this account's VPN status and active configuration link |
| `6project vpn link` | Print the active VPN configuration URL |
| `6project vpn enable --method openvpn\|wireguard [--dns-provider PROVIDER]` | Create VPN access |
| `6project vpn disable` | Disable VPN access |
| `6project bgp show` | Show BGP account state |
| `6project bgp status` | Run BGP status on the assigned POP |
| `6project bgp routes` | Show routes through the dashboard API |
| `6project bgp enable` / `disable` | Change BGP state |
| `6project bgp route-mode none\|default\|full` | Change the supported route mode |
| `6project rdns list` | List PTR records |
| `6project rdns add --ip IPV6 --target HOSTNAME` | Queue a PTR record |
| `6project rdns delete RECORD_ID` | Queue removal of an active PTR record |
| `6project rdns nameservers show` | Show the reverse-zone delegation for an active 6Project pool-owned routed /48 |
| `6project rdns nameservers set --servers NS1,NS2[,NS3,NS4]` | Queue a nameserver delegation/update for an eligible pool-owned /48 |
| `6project rdns nameservers delete` | Queue removal of the pool-owned /48 nameserver delegation |
| `6project configure` | Guided setup: username, API URL, and hidden direct token entry |
| `6project update` | Verify and install the latest checksum-verified GitHub release |

On an interactive terminal, `6project status` shows the account's assigned POP, real monitoring metrics for the available 7d/30d/90d windows, POP services, incidents, maintenance, and personal tunnel/BGP/VPN/rDNS state. It intentionally hides the VPN configuration URL; run `6project vpn link` to retrieve it.

Illustrative terminal output (test fixture, not a live monitor result):

```text
NETWORK OVERVIEW ───────────────────────────────────────────────────────────
  ●  OPERATIONAL
  Assigned POP      USA - Dallas, Texas
  Updated           2026-12-22T20:20:53Z

NETWORK HEALTH ─────────────────────────────────────────────────────────────
  Availability ███████████████████▉  99.47% (7d)
    Coverage 100.00%  ·  Checks 1515

SERVICES ───────────────────────────────────────────────────────────────────
  ●  Dallas, Texas  OPERATIONAL

INCIDENTS ──────────────────────────────────────────────────────────────────
  No active or recorded incidents for your POP

MAINTENANCE ────────────────────────────────────────────────────────────────
  No scheduled maintenance for your POP

YOUR CONNECTIVITY ──────────────────────────────────────────────────────────
  ◉  IPv6 tunnel      Configured
    Type          GRE6
  ○  BGP              Not enabled for this account
      Your ASN: AS65000
  ◉  WireGuard VPN    Enabled
    Method        WireGuard
      Run: 6project vpn link
  ○  rDNS             No PTR records

QUICK LINKS ────────────────────────────────────────────────────────────────
  ↗  Looking Glass  https://lg.6project.org
```

Use `--no-banner` to hide the optional identity header, `--no-color` or `--plain` to disable color, and `NO_COLOR=1` for the standard environment-variable behavior.

All write operations require their matching API scope. API-side eligibility checks still apply. Routed /48 nameserver delegation is available only for an active 6Project pool-owned /48; customer-owned Bring Your Space prefixes remain excluded and must be managed by their holder. Routed Prefix ordering, payment and transport workflows remain dashboard-only.

Destructive or DNS-changing commands (`tunnel delete`, `vpn disable`, `bgp disable`, `rdns delete`, and routed /48 nameserver changes) ask for confirmation in an interactive terminal. For automation, pass `--yes` explicitly; without a terminal or `--yes`, these commands do not send a request.

## Examples

```sh
6project profile
6project tunnel show
6project tunnel status
6project vpn link
6project bgp show
6project rdns list
```

Create a WireGuard profile, when allowed by the account and token:

```sh
6project vpn enable --method wireguard --dns-provider cloudflare
6project vpn link
```

The `vpn link` command prints only HTTPS links on a `6project.org` hostname. It does not automatically download, open, or install a VPN profile. Treat the URL as sensitive while it is valid.

## API behavior and security

- Production requests go only to `https://api.6project.org/api/v1`.
- New dashboard tokens require the matching username header as well as the bearer token; existing tokens remain compatible until rotated.
- Redirects are not followed, preventing a bearer token from being sent to a redirected host.
- The CLI uses API scopes and server-side ownership checks; it cannot select another user's account.
- Every POST gets a fresh idempotency key. If a request returns `409 request_in_progress`, wait and inspect the service state before trying again.
- API `429` responses are shown with their server message. The CLI does not retry blindly or evade rate limits.
- VPN configuration links are credentials in practice. Do not paste them into public issues or logs.
- Local config contains the API token. Restrict access to the OS account and revoke the token if the machine or file is exposed.
- `6project configure` asks for the dashboard username and an API URL prefilled with `https://api.6project.org`, then reads a pasted token without echoing it. It verifies `/me` before saving. The URL is normalized to `/api/v1`. For scripted setup, `auth login --token-file` and `auth login --token-stdin` remain available.
- On interactive launches, including `6project` and `6project help`, the CLI checks GitHub Releases at most once per 24 hours and prints an update notice before the help/banner when a newer tagged release is available. This works with both prebuilt binaries and `go install` versions. Run `6project update` to download the matching OS/architecture binary, validate its SHA-256 against the release `checksums.txt`, then replace the executable. Releases are produced by the repository workflow when a `v*` tag is pushed.
- Release checksums are published beside their binaries over HTTPS. They detect corruption and mismatched assets; they are not a separately signed release attestation.
- During operations, terminal mode shows a short request spinner and checkpoint status. It reports what the API returned and does not claim a backend provisioning checkpoint that the API did not provide.

The CLI does not make the API invulnerable. Report suspected vulnerabilities privately using the contact route at <https://6project.org>; do not include live tokens or VPN links.

## Development and tests

```sh
go test ./...
go vet ./...
go test -race ./...
go build -trimpath ./cmd/6project
GOOS=linux GOARCH=amd64 go build -trimpath -o /tmp/6project-linux ./cmd/6project
GOOS=darwin GOARCH=arm64 go build -trimpath -o /tmp/6project-macos ./cmd/6project
GOOS=windows GOARCH=amd64 go build -trimpath -o /tmp/6project-windows.exe ./cmd/6project
```

The CLI uses only the documented API and has no connection to the routed-prefix order/payment flow.
