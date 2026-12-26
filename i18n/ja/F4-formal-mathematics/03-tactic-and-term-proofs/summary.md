---
title: 概要
---

- 戦術状態は目標のリストであり、それぞれが仮説のコンテキストとターゲット タイプ (@def:tac-tactic-state) です。戦術は最初のゴールに作用します。目標を閉じたり、変更したり、複数の目標に分割したりできます。
- それぞれの目標は、まだ終わっていない学期の穴です。戦術証明が穴を埋め、ゴールがなくなった場合、その項は証明項 (@def:tac-proof-term、@def:tac-tactic-proof) になります。 `#print` がそれを示しています。
- 基本的な戦術にはそれぞれ短い用語が書かれています。 `intro` は `fun`、`apply` はアプリケーション、`constructor` と `use` はコンストラクターを作成します。 `obtain` はエリミネーターを書き込み、`left` と `right` は `∨` の注入を書き込み、`exfalso` は `False` の消去を書き込みます。 `by_contra` は矛盾による証明を書き、`induction` は帰納的です。
- 項証明は、匿名コンストラクター、パターン付き `fun`、`match`、`▸`、`have`、および `show ... from` (@def:tac-term-proof) を使用して項を直接書き込みます。 `by` ブロックは項の一部を埋めることができ、`exact` および `refine` は戦術証明に項を入れます。
- `show_term` は戦術ブロックが構築する用語を出力し、`exact?` と `apply?` は目標を閉じる補題をライブラリで検索します。
- 等しいのは、コンストラクター `Eq.refl` が 1 つある誘導型 `Eq` です。書き換えは目標を動機に抽象化し、その用語は新しい目標 (@prop:tac-rw-is-eq-rec) の証明に適用される `Eq.mpr (congrArg P h)` です。 `funext`、`ext`、`congr`、および `calc` は、方程式を作成するための他のツールです。
- 長い証明は、`have` と `suffices`、フォーカス ドット、`case`、`all_goals`、`<;>` から構造を取得し、後で使用する仮説の名前を取得します。
- 推敲によってソーステキストが用語に変換され、戦術が実行されます (@def:tac-elaboration)。カーネルは用語をチェックし、そのタイプをステートメント (@def:tac-proof-kernel) と比較します。したがって、戦術に信頼は必要ありません。これがデ・ブルーインの基準 (@rem:tac-de-bruijn) です。 @alg:tac-goal-engine のエンジンはそれを Go で表示します。
- Leanは、`propext`、`Quot.sound`、`Classical.choice` (@def:tac-standard-axioms) の 3 つの公理を信頼します。排中はそれらの定理(@prop:tac-em-from-choice)です。 `#print axioms` は定理が使用する公理をリストし、`native_decide` による証明によりコンパイラーを信頼する公理が追加されます。
