---
title: 概要
---

- すべてのタイプのうちの 1 つのタイプではタイプ理論に一貫性がなくなるため、Leanは `Prop : Type`、`Type : Type 1` など (@sec:univ-why、@fig:univ-opening) の宇宙の塔を構築します。
- 累積ユニバースは、各タイプのユニバースを次のユニバースに入れます (@def:univ-cumulative、@fig:univ-cumulative)。このルール (@prop:univ-ulift) の代わりに、`ULift` および `PLift` を使用したLean リフト タイプ。
- Π タイプはその部分のレベルの $\mathrm{imax}$ に存在するため、`Prop` への Π タイプは命題 (@def:univ-level、@def:univ-imax、@fig:univ-imax、@prop:univ-imax-prop) です。
- レベル間の関係 $l \le m$ は、$2^n$ ケース (@alg:univ-levels、@thm:univ-level-decidable、@fig:univ-constraints) への分割によって決定されます。レベル変数を含む宣言には、各レベル (@prop:univ-polymorphism) にインスタンスがあります。
- `Prop` は予測不可能 (@prop:univ-prop-impredicative、@fig:univ-prop) であり、システム F のエンコーディングを元に戻します。代償として、`Or` および他のほとんどの命題には大きな消去法がありません (@thm:univ-no-large-or)。
- `Type : Type` を使用すると、ハルケンスの用語は $\bot$ (@thm:univ-hurkens、@fig:univ-hurkens) を証明します。 $s : s$ および $(s, s)$ を含むすべてのシステムには一貫性がなく、この用語には正規形 (@thm:univ-girard、@alg:univ-hurkens、@fig:univ-loop) がありません。
- 命題の任意の 2 つの証明は、Lean (@prop:univ-irrelevance) では定義上等しいです。コンストラクターを持たない命題、または引数が証明またはインデックスである 1 つのコンストラクターを持つ命題のみが、すべてのソート (@def:univ-subsingleton-elim、@thm:univ-subsingleton、@alg:univ-subsingleton、@fig:univ-elimination) に排除されます。したがって、`∃` はその証人 (@prop:univ-exists-truncated) を隠します。
- 集合モデルでは、`Prop` は 2 つの真理値の集合であり、`Type u` はアクセスできない基数 (@fig:univ-sizes) のステージ $V_\kappa$ です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $*$、$\square$、$\triangle$ |ハルケンのシステム$\lambda U^-$の種類 | |
| $\mathrm{El}$ |タルスキー流の宇宙の解読 | @sec:univ-hierarchy |
| $\mathrm{imax}\,l\,m$ | $m$ が 0 の場合は 0 であるレベル、それ以外の場合は $l$ と $m$ の最大値 | |
| $[\![l]\!]_\rho$ |評価 $\rho$ におけるレベル式の値 | |
| $l \le m$、$l \equiv m$ |すべての評価のレベルの不等価性と等価性 | |
| $\bot$、$\neg A$ | $\Pi q{:}*.\,q$ および $A \to \bot$ | |
| $\mathcal{P}X$ | $X$ 上の述語 $X \to *$ | |
