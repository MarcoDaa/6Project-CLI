# Contributing

Keep the CLI a thin client of the documented 6Project user API. Do not add Routed Prefix or payment workflows, direct POP SSH operations, arbitrary shell execution, or credential bypasses.

Before proposing a change:

```sh
gofmt -w cmd internal
go test ./...
go vet ./...
```

Changes to API authentication, release downloads, or local credential handling must include tests. Do not include live API tokens, account exports, VPN links, or user data in issues, fixtures, or pull requests.
