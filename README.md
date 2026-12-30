<img src="brand/icon.png" alt="Kagom Combat Addon" width="144" align="right" />

# Kagom Combat Addon

[日本語](README.ja.md) · [Agent guide](AGENTS.md)

Official independent Combat addon. It reads only authorized snapshots/queries, plans combat effects, and returns an EffectPlan; Core is the sole state authority.

## Repository layout

- `cmd/combat`: service and offline describe/schema/validate-config commands.
- `internal/combat`: combat action and effect planning.
- Dependency: Kagom Addons SDK; no Core or database dependency.
- Runtime package: Linux amd64 executable plus SHA-256-verified manifest (protocol v2).

## Development

Use Go 1.26 or later. Build independently with `GOWORK=off`; a local go.work may be used for editing multiple checkouts.

```sh
export GOWORK=off
go test ./...
go vet ./...
go build ./cmd/combat
go run ./cmd/combat --command describe
go run ./cmd/combat --command schema
# Linux with zip: package protocol v2
sh scripts/package.sh
```

## Scope and compatibility

Runtime rules are passed by Core and validated by this addon. The legacy shared combatconfig is transitional. Do not alter state ownership, bypass admission or use a database from the addon.

Pre-release development; the public source does not imply a license grant. A project license has not yet been selected.
