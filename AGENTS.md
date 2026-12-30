# Kagom Combat Addon agent instructions

English is canonical; [Japanese translation](AGENTS.ja.md).

- Read [README.md](README.md) first. Official independent Combat addon. It reads only authorized snapshots/queries, plans combat effects, and returns an EffectPlan; Core is the sole state authority.
- Runtime rules are passed by Core and validated by this addon. The legacy shared combatconfig is transitional. Do not alter state ownership, bypass admission or use a database from the addon.
- Keep changes scoped and tests reproducible. Run `GOWORK=off go test ./...` and `go vet ./...`. Do not commit local go.work, build outputs, deployment credentials, private game data, or personal environment details.
- Use versioned SDK dependencies, not permanent local replace directives. Do not alter the private game or live deployment as part of library development.
- Update English docs first and the Japanese translation in the same change. Never hand-edit generated protobuf code.
- For the domain workflow, read [.agents/skills/develop-combat-addon/SKILL.md](.agents/skills/develop-combat-addon/SKILL.md).
