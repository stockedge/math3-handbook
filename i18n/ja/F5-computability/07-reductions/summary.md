---
title: 概要
---

- $A$ から $B$ への多対 1 の削減 $f$ は合計であり、$x \in A \iff f(x) \in B$ で計算できます。 1 対 1 のリダクションは単射的リダクション (@def:rice-many-one、@fig:rice-reduction) です。削減が構成され、それに伴って決定可能性が低下するため、決定不可能性が上昇します (@prop:rice-transitive、@prop:rice-down)。 $K$ と $K_0$ は互いに縮小します (@prop:rice-k-k0)。
- 全体性、等価性、$0$ での停止、空性、定数 $0$ は、s-m-n 定理 (@prop:rice-totality、@prop:rice-equivalence) で構築された 1 つのプログラムでは決定できません。
- ライスの定理: $\emptyset$ と $\mathbb{N}$ 以外のすべてのインデックス セットは決定不可能です。プログラムのテキストまたはその実行時間のプロパティはカバーされていません (@def:rice-index-set、@thm:rice-rice、@fig:rice-rice)。
- Post 対応の問題は決定不可能です。マシンのインスタンスは、実行が停止したときに正確に一致します。 1 文字以上で決定可能です (@def:rice-pcp、@lem:rice-pcp-run、@thm:rice-pcp、@prop:rice-pcp-unary、@fig:rice-pcp、@fig:rice-pcp-from-tm)。
- 半群の文章問題は、機械の決定論的 Thue システムでは決定できません。有限提示群の文章問題やタイル張り問題も決定不能です(@def:rice-thue-system、@thm:rice-word-semigroups、@thm:rice-word-groups、@thm:rice-tiling、@fig:rice-thue、@fig:rice-wang)。
- チャーチの定理: マシンの実行は、マシンが停止するときに正確に有効となる一次文であるため、有効性は決定できません (@prop:rice-tableau-sentence、@thm:rice-church、@fig:rice-tableau)。
- $3 \times 3$ 整数行列の死亡率とヒルベルトの 10 番目の問題は決定できません。それぞれの質問には答えがあり、失敗するのは一律の方法 (@thm:rice-mortality、@fig:rice-mortality) です。

|記号 |意味 |セクション |
| --- | --- | --- |
| $A \le_m B$ | $A$ は $B$ に多対 1 で還元可能です | |
| $A \le_1 B$ | $A$ は $B$ に 1 対 1 で還元可能です | |
| $\mathrm{Tot}$ |全体関数のインデックス | @sec:rice-programs |
| $\mathrm{Eq}$ |同じ関数のインデックスのペア | @sec:rice-programs |
| $E$ |空の関数のインデックス | @sec:rice-programs |
| $\mathrm{PCP}$ |一致する対応問題のインスタンス | @sec:rice-pcp |
| $D_{M, w}$ |入力 $w$ 上のマシン $M$ のインスタンス | |
| $T_M$ |マシン $M$ の半木系 | |
| $x \sim y$ | $x$ と $y$ は、Thue システムでは同等です。 |
| $\sigma_w$ | $w$ での実行を説明する文 | |
