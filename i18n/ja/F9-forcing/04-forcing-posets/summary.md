---
title: 概要
---

- In a forcing poset, $p \le q$ says that $p$ is stronger. Two conditions are compatible if they have a common extension, and an antichain consists of pairwise incompatible conditions (@def:fpos-poset).
- A set is dense if each condition has an extension in it, and predense if each condition is compatible with one of its members (@def:fpos-dense). Each dense set contains a maximal antichain (@lem:fpos-maximal-antichain).
- Some filter meets each set of a countable list of dense sets (@lem:fpos-rasiowa-sikorski). So a countable transitive model $M$ has generic filters, and they are not in $M$ if the poset is atomless (@prop:fpos-not-in-model).
- $\operatorname{Fn}(I, J)$ の汎用フィルターは、$I$ から $J$ までの関数から計算でき、この関数が返されます (@prop:fpos-generic-function)。これは、新しいリアル、$\omega$ から $\lambda$ へのマップ、またはさまざまなリアルのリストにすることができます。
- 一般的に言えば、$M$ (@prop:fpos-equivalent) の開いた密集セット、または最大アンチチェーンを満たすだけで十分です。汎用フィルターは、メンバー (@prop:fpos-dense-below) の下に密な $M$ 内の各セットを満たします。
- $\operatorname{Fn}(\omega, 2)$ の密集合は、$2^\omega$ (@thm:fpos-baire) の密開集合に対応し、2 つの可算密次数の同型はフィルター (@thm:fpos-back-and-forth) から得られます。
- 各ポーズセットには、完全なブール代数の非ゼロ要素が密に埋め込まれており、この代数は固有です (@thm:fpos-completion)。
- 高密度の埋め込みは、汎用フィルターを両方向に伝送します (@lem:fpos-dense-embedding)。すべての可算的な原子のないポーズセットは同じ仕事をします (@thm:fpos-countable-atomless)。
- $\operatorname{Fn}(I, J, \kappa)$ は弱均質です (@prop:fpos-cohen-homogeneous)。したがって、何も言及していないステートメントには特別な条件は関係ありません。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathbb{P}$ |次数 $\le$ および最大の要素 $\mathbb{1}$ を持つ強制法ポーズセット | |
| $p \perp q$ | $p$ と $q$ は互換性がありません | |
| $\operatorname{Fn}(I, J, \kappa)$ | $I$から$J$の一部の要素が$\kappa$未満の関数。 $\operatorname{Fn}(I, J)$ には有限のものがあります。 @sec:fpos-posets |
| $\mathord{\downarrow} D$ | $D$ の一部の要素の下の条件 | |
| $N_p$ | $x \in 2^\omega$と$p \subseteq x$のセット | |
| $B^+$ |ブール代数 $B$ | の非ゼロ要素|
| $\neg U$ | the largest open set without a common point with $U$ | |
| $\operatorname{RO}(X)$ | the algebra of the regular open sets of $X$ | |
