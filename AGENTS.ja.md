# Kagom Combat Addon エージェントガイド

英語版 [AGENTS.md](AGENTS.md) が正本。

- 先に[README.ja.md](README.ja.md)を読む。公式の独立Combatアドオン。許可されたSnapshot/Queryのみを読み、戦闘効果を計画してEffectPlanを返す。状態確定はCoreの責務。
- ランタイムルールはCoreから渡され、Addon側でも検証する。既存の共通combatconfigは移行用。状態の所有権を変えたり、導入検証を迂回したり、AddonからDBを更新したりしない。
- 変更を必要な範囲に限定しテストを再現可能にする。`GOWORK=off go test ./...`と`go vet ./...`を実行。ローカルgo.work、ビルド出力、認証情報、個人ゲームのデータや個人環境の詳細をコミットしない。
- SDK依存はバージョン指定し、恒久的なローカルreplaceを使わない。ライブラリ開発では個人ゲーム・本番を変更しない。
- 英語文書を先に更新し、日本語訳を同じ変更で更新する。生成Protobufコードは手編集しない。
- 専門ワークフローは[日本語Skill](.agents/skills/develop-combat-addon/references/ja.md)を参照。
