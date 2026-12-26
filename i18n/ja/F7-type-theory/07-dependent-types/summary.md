---
title: 概要
---

- Π 型 $\Pi x{:}A.B$ は、結果の型が引数 (@def:dept-pi) を指定する関数の型です。矢印と$\forall$がそれに該当します（@prop:dept-arrow、@prop:dept-forall-rules）。
- Σ タイプ $\Sigma x{:}A.B$ は、2 番目のタイプが最初の部分 (@def:dept-sigma) に依存するペアを保持します。 `Exists` は命題のみを消去するため、最初の射影 (@prop:dept-exists) はありません。
- 純粋な型システム (@def:dept-pts) には主語削減 (@thm:dept-subject-reduction) があります。 λ-cube には 8 個 (@thm:dept-cube) があり、システム F は $\lambda 2$ (@prop:dept-system-f) です。
- 構築計算 $\lambda C$ には 4 つのルール (@def:dept-coc) がすべてあり、高次ロジックがエンコードされ、強力に正規化されています (@thm:dept-coc-sn)。
- 変換では、評価による正規化 (@prop:dept-nbe) によって計算された正規形 (@thm:dept-decidable) が比較されます。双方向チェックでは、モード (@thm:dept-bidirectional) の変更時にのみ使用されます。
- Lean では、エラボレータが暗黙の引数を入力し、カーネルが完全な用語 (@fig:dept-elaboration) をチェックします。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\Pi x{:}A.B$ |各 $a : A$ を $B[x := a]$ の項に送信する関数の Π タイプ | |
| $\Sigma x{:}A.B$ | $a : A$ と $b : B[x := a]$ のペアのΣ型 | |
| $\mathrm{fst}$ |ペアの最初の投影 | @sec:dept-sigma |
| $\mathrm{snd}$ |ペアの 2 番目の投影 | @sec:dept-sigma |
| $*$ |純粋な型システムにおける型の種類 | @sec:dept-cube |
| $\square$ |純粋な型システムにおける種類の種類 | @sec:dept-cube |
| $(s_1, s_2, s_3)$ |純粋な型システムの規則 | @sec:dept-cube |
| $\lambda C$ |構成の微積分、4 つの規則すべてを備えた λ 立方体の角 | @sec:dept-coc |
| $A \equiv B$ |変換 | @sec:dept-checking |
| $\Gamma \vdash t \Rightarrow A$ | $t$ はタイプ $A$ を推測します。 |
| $\Gamma \vdash t \Leftarrow A$ | $t$ は、タイプ $A$ と照合します。 |
| $(c : A)$ |注釈 | @sec:dept-checking |
