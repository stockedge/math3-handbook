---
title: 概要
---

- 一貫性を証明するには、より強力な理論が必要です (@prop:tstr-second-incompleteness)。相対的一貫性と一貫性強度は理論を順序付けます (@fig:tstr-opening)。
- 一貫性は、正規化と閉じた正規項の形状 (@thm:tstr-normalization-consistency)、またはモデル (@fig:tstr-two-ways) から得られます。
- 公理がない場合、`Nat` 型の各閉じた項は、正確に 1 つの数値 (@def:tstr-canonicity、@thm:tstr-canonicity) と等しくなります。Leanの公理はこれを破り (@prop:tstr-choice-breaks-canonicity、@fig:tstr-canonicity)、@alg:tstr-canonical がどこにあるかを見つけます。
- 集合モデルは、Πを集合の積 (@def:tstr-set-model、@fig:tstr-set-model) として読み取ります。それは音 (@thm:tstr-set-model) であり、Leanの公理が当てはまります (@prop:tstr-axioms-sound)。有限集合上では計算可能です (@alg:tstr-finite-model、@fig:tstr-finite、@prop:tstr-finite-model)。
- Leanのセットモデルはアクセス不可（@fig:tstr-universes）です。Leanは ZFC を上回り、ZFC を下回っていますが、十分なアクセス不能 (@thm:tstr-werner、@fig:tstr-werner、@thm:tstr-carneiro、@prop:tstr-lean-zfc) があります。
- 宇宙と W タイプを使用した Martin-Löf タイプ理論は CZF (@thm:tstr-aczel、@fig:tstr-aczel) を解釈します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathrm{Con}_T$ |理論 $T$ が矛盾しないことを示す算術文 | |
| $\underline{k}$ |帰納法における $k$ の数値、$\mathrm{Nat.succ}$ は $k$ 回を $\mathrm{Nat.zero}$ に適用します。 @sec:tstr-canonicity |
| $[\![A]\!]\gamma$ |セットモデルが環境 $\gamma$ でタイプ $A$ に与えるセット。 |
| $\mathsf{ZFC}_n$ |アクセスできない基数は $n$ であるという公理を使用した ZFC | |
| $\mathrm{CIC}_n$ | Werner の番号付けにおける $n$ 宇宙 $\mathrm{Type}_1$ から $\mathrm{Type}_n$ の帰納的構成の微積分。 |
