---
title: 概要
---

- $\Sigma_n$ 関係には、決定可能な関係の前に、無制限の量化子の $n$ 交互ブロック (最初の $\exists$) があります。ペアリングはブロックを縮小し、クラスは $\wedge$、$\vee$、および有界数量子 (@def:ahier-sigma-n、@prop:ahier-contraction、@thm:ahier-closure) の下で閉じられます。
- $\mathrm{Tot}$ は $\Pi_2$ 完全、$\mathrm{Fin}$ は $\Sigma_2$ 完全、$\mathrm{Cof}$ は $\Sigma_3$ 完全 (@thm:ahier-tot、@prop:ahier-fin、@prop:ahier-cof) です。
- オラクルの実行の停止は、オラクルの有限部分に依存します。 $\le_T$ は予約注文です (@def:ahier-oracle、@prop:ahier-use、@prop:ahier-preorder)。
- ジャンプ $A'$ は c.e.です。 $A$ では計算不可能、$A$ では計算不可能、およびセットの $\le_1$-complete $A$ (@thm:ahier-jump、@prop:ahier-jump-monotone) で。
- ポストの定理: $\Sigma_{n + 1}$ 集合は c.e. の集合です。 $\emptyset^{(n)}$ で、$\Delta_{n + 1}$ は $\emptyset^{(n)}$ で計算可能なものを設定します。つまり、$n \ge 1$ (@thm:ahier-post、@thm:ahier-proper) の場合は $\Sigma_n \ne \Pi_n$ です。
- 極限補題: 計算可能な推測が $\chi_A$ (@thm:ahier-limit、@prop:ahier-expansionary) に収束するとき、$A$ は正確に $\Delta_2$ になります。
- $\mathrm{Tr}_{\Sigma_n}$ は $\Sigma_n$ 完全であり、$\mathrm{Tr}$ は算術ではありません (@prop:ahier-truth)。
- リンク: ジャンプは計算可能な適切な順序 (@fig:ahier-ordinals) に沿って反復されます。

|記号 |意味 |セクション |
| --- | --- | --- |
| $\Sigma_n$ | $n$ の量化子の交互ブロックとの関係、決定可能な関係の前の最初の存在。 |
| $\Pi_n$ |決定可能な関係の前にある、最初の普遍的な量化子の交互ブロックである $n$ との関係。 |
| $\Delta_n$ | $\Sigma_n$ と $\Pi_n$ の両方であるリレーション | |
| $\mathrm{Cof}$ |有限領域を持つインデックス | @sec:ahier-index-sets |
| $\varphi^A_e$ |オラクル $A$ を使用してオラクル プログラム $e$ によって計算された部分関数 | |
| $W^A_e$ | $\varphi^A_e$のドメイン | |
| $A \le_T B$ | $A$ は $B$ にチューリング還元可能です | |
| $A \equiv_T B$ | $A \le_T B$ および $B \le_T A$、チューリング等価物 | |
| $A'$ | $A$ のジャンプ、$\varphi^A_e(e)$ が定義された数値 $e$ | |
| $\emptyset^{(n)}$ |空セットの $n$ 番目のジャンプ | |
| $\mathrm{Tr}_{\Sigma_n}$ |真の$\Sigma_n$文のコード | |
