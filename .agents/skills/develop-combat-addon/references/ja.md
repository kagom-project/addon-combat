# Kagom Combat Addon ワークフロー（日本語訳）

英語のSKILL.mdが正本。

1. SDK契約とCombatの設定・スキーマを読む。ゲームルールはAddonに置き、Coreに入れない。
2. 検証済みEffectPlanまたはActionRejectionだけを返す。Core状態を書き込まず、信頼できない消費量の受理や許可されたQueryの迂回を行わない。
3. 正常・不正ルール、schema/describe/validate-config、副作用のないことを検証する。go test ./...とgo vet ./...を実行する。
4. Linuxでscripts/package.shを実行し、ZIPの内容がcombatとmanifest.jsonだけで、ハッシュが一致することを確認する。互換配布とする前にCoreで導入試験する。
