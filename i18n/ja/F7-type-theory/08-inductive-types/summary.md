---
title: 概要
---

- システム T は、単純に型付けされた計算 (@def:indt-system-t、@fig:indt-system-t) に、各型の数値とリカーサー $R_A$ を追加します。その項は強力に正規化されており (@thm:indt-system-t-sn)、ペアノ算術が合計を証明する関数を定義しています (@thm:indt-system-t-pa)。
- 宣言は、形成、導入、削除、および計算ルール (@def:indt-declaration、@fig:indt-opening) を与えます。リカーサーには、各コンストラクターの軽微な前提、各再帰引数の仮説、および値 (@def:indt-recursor、@fig:indt-recursor) に依存する動機があります。その ι ルールは型 (@thm:indt-recursor-type) を維持します。各再帰引数の型が $T\,\vec{p}$ である場合、$n$ コンストラクターを持つ値は $n$ ι ステップ (@prop:indt-iota、@fig:indt-iota) を受け取り、`Prop` への帰納 (@prop:indt-induction) になります。
- 負のコンストラクターは正規形のない項を与え、`Prop` では `False` (@thm:indt-negative、@fig:indt-negative) の証明となるため、宣言は厳密に正 (@def:indt-positive) である必要があります。
- W タイプは、十分に根付いたツリー (@def:indt-w-type、@fig:indt-w-tree) のタイプです。これらは、関数拡張性 (@prop:indt-nat-w) までの ℕ、リストおよびツリーを保持し、初期代数 (@thm:indt-w-initial) です。
- ファミリには、コンストラクターが修正するインデックス (@def:indt-family、@fig:indt-families) があります。構造体は、リカーサー (@prop:indt-projection) からの射影を備えた 1 つのコンストラクター型です。
- Lean は、`brecOn` (@prop:indt-compile、@fig:indt-compile) による構造再帰と、方程式が定理である `Acc` および `WellFounded.fix` (@prop:indt-acc、@fig:indt-acc) による十分に根拠のある再帰をコンパイルします。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $R_A$ |タイプ $A$ のシステム T のリカーサ | |
| $\underline{k}$ |システム T の $k$ の数字 | |
| $T.\mathrm{rec}$ |帰納型 $T$ のリカーサ | |
| $M_c$ |コンストラクター $c$ の小前提 | |
| $\mathrm{W}_{a : A}\,B\,a$ | W タイプのラベル $A$ とブランチ $B$ | |
| $\mathrm{sup}\,a\,f$ |ラベル $a$ を持つ W ツリーのノード | |
| $b_l$ | $l$ の末尾の値の表 | |
