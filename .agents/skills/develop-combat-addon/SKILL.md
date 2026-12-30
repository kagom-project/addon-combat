---
name: develop-combat-addon
description: Implement or verify Kagom combat rules, EffectPlans, declarative configuration, and packaged independent addon releases.
---

# Kagom Combat Addon workflow

1. Read the SDK contracts and the Combat config/schema. Keep domain rules in the addon, not Core.
2. Return only a validated EffectPlan or ActionRejection; never write Core state, accept untrusted costs, or bypass authorized queries.
3. Test normal/invalid rules, schema/describe/validate-config, and no unintended side effects. Run go test ./... and go vet ./....
4. Run scripts/package.sh on Linux; confirm ZIP contains exactly combat and manifest.json and the manifest hash matches. Test installation via Core before calling a distribution compatible.

Japanese translation: [references/ja.md](references/ja.md).
