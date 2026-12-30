<img src="brand/icon.png" alt="Kagom Combat Addon" width="144" align="right" />

# Kagom Combat Addon

[English (canonical)](README.md) · [エージェントガイド](AGENTS.ja.md)

公式の独立Combatアドオン。許可されたSnapshot/Queryのみを読み、戦闘効果を計画してEffectPlanを返す。状態確定はCoreの責務。

## 構成

- `cmd/combat`：サービス本体とオフラインのdescribe/schema/validate-config。
- `internal/combat`：戦闘Action・効果計画。
- 依存先はKagom Addons SDKのみ。Core・DBへの直接依存なし。
- 配布形式：Linux amd64実行ファイル＋SHA-256検証付きManifest（protocol v2）。

## 開発

Go 1.26以上。単体のビルドは`GOWORK=off`で確認する。複数リポジトリの開発時はローカルのgo.workを利用できる。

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

## 範囲と互換性

ランタイムルールはCoreから渡され、Addon側でも検証する。既存の共通combatconfigは移行用。状態の所有権を変えたり、導入検証を迂回したり、AddonからDBを更新したりしない。

プレリリース開発中。ソース公開自体はライセンスの許諾を意味しない。ライセンスは未選定。
