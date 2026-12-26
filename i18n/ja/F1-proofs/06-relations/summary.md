---
title: 概要
---

- $A$ から $B$ への関係は、$A \times B$ のサブセット $R$ であり、$a \mathrel{R} b$ は $(a, b) \in R$ (@def:relation) を意味します。有限集合上の関係は、0 と 1 の表、または有向グラフです。関数のグラフは、ドメインの各要素に対して正確に 1 つのペアを持つ関係です。各関係には逆の $R^{-1}$ があります。
- $A$ の関係は、帰納的、対称、反対称、推移的 (@def:reflexive、@def:rel-symmetric、@def:antisymmetric、@def:transitive) にすることができます。各性質を任意の要素で証明し、1 つの反例で反証します。
- 同値関係は帰納的、対称的、推移的です (@def:equivalence-relation)。そのクラス $[a]$ は空ではなく、2 つのクラスは等しいか素です。まさに$a \sim b$(@prop:class-equal-or-disjoint)のときの$[a] = [b]$。合同法 $n$ が主な例です。
- $A$ のパーティションは、和集合が $A$ (@def:partition) である空ではないペアごとに素なサブセットのセットです。同値関係とパーティションは同じデータ(@thm:equivalence-partition)です。
- 商集合 $A/{\sim}$ はクラス (@def:quotient-set) の集合です。同等の代表が同じ値を与える場合、そのルールは明確に定義されており、その場合は関数 (@prop:well-defined-quotient-map) になります。 $\mathbb{Z}_n$ の加算と乗算は明確に定義されており、整数は自然数のペア (@def:int-pair、@prop:int-from-pairs) のクラスです。
- 半順序は帰納的、反対称、推移的 (@def:partial-order) であり、全順序は任意の 2 つの要素が比較可能な半順序 (@def:total-order) です。ハッセ図はその表紙によって有限の部分順序を描きます。
- 最も偉大な要素は何よりも優先されます。最大要素の上には何もありません。 $S$ の上限は $S$ の各要素を超えており、最小上限 $\sup S$ は上限の最小値 (@def:least-upper-bound) です。存在する場合 (@prop:lub-unique) は一意ですが、$\mathbb{Q}$ では存在しない可能性があります。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $a \mathrel{R} b$ | $a$ は、関係 $R$ | によって $b$ に関連付けられています。 |
| $R^{-1}$ | $R$ の逆関係 | |
| $\Delta_A$ | $A$ の対角、等価関係 | |
| $a \sim b$ | $a$ は $b$ と同等です | |
| $a \equiv b \pmod{n}$ | $a$ は、$n$ を法とした $b$ と合同です。 |
| $[a]$ | $a$ の同値類 | |
| $A/{\sim}$ | $\sim$ による $A$ の商集合 | |
| $\mathbb{Z}_n$ | $n$ を法とする整数 | |
| $a \preceq b$ | $a$ は半順序で $b$ より下です | |
| $a \prec b$ | $a \preceq b$ および $a \neq b$ | |
| $\sup S$ | $S$ の最小上限 | |
| $\inf S$ | $S$ の最大下限 | |
