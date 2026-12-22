# Security Policy

## Reporting

Do not post active API tokens, VPN profile links, account identifiers, or suspected exploitable details in public issues. Contact 6Project through <https://6project.org> and include a safe reproduction with all credentials removed.

## CLI security boundaries

- Production API credentials are sent only to `api.6project.org` over HTTPS.
- Redirects are not followed for API requests.
- Local API tokens are stored in the current user's config directory; POSIX permissions are restricted to that user. Windows uses the current user's profile ACL. The token is not encrypted by this CLI.
- VPN config links are treated as sensitive and are only displayed when they use HTTPS on a `6project.org` host.
- The updater limits hosts, response sizes, redirects, and verifies SHA-256 checksums before replacing the executable. Checksums are not a separate cryptographic signature.
- The CLI delegates account authorization, rate limits, scope enforcement, and provisioning validation to the 6Project API.

Users should revoke a token from the dashboard if its local config file or device is exposed.
