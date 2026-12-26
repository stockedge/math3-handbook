---
title: 概要
---

- クラトフスキーペアは$(a, b) = \{\{a\}, \{a, b\}\}$（@def:zrel-kuratowski-pair）です。 $a = c$ および $b = d$ (@thm:zrel-pair) の場合にのみ、$(a, b) = (c, d)$ を満たします。座標はセットから返されます: $\bigcap p = \{a\}$ および $\bigcup p = \{a, b\}$。
- $A \times B$商品は$\mathcal{P}(\mathcal{P}(A \cup B))$を分割(@prop:zrel-product-set、@def:zrel-product)してセットにした商品です。リレーションはペアのセットです。その領域と範囲は $\bigcup \bigcup R$ であり、その逆、合成、制限、イメージがセットになります。
- 関数は、ドメインの各要素が 1 つの値 (@def:zrel-function) を持つ関係です。 $A$ から $B$ までの関数はセット $B^A \subseteq \mathcal{P}(A \times B)$ (@prop:zrel-functions-set) を形成します。家族、その組合、そしてその製品はセットです。
- 後継は $S(x) = x \cup \{x\}$ (@def:zrel-successor) であり、その要素がそのサブセットである場合、セットは推移的です (@def:zrel-transitive)。フォン ノイマン自然数は $0 = \emptyset$、$1 = \{0\}$、$2 = \{0, 1\}$ であり、$\omega$ が最小帰納集合 (@def:zrel-omega) です。それぞれの自然および $\omega$ は推移的です (@prop:zrel-nat-transitive)。
- $\omega$ の帰納は、$\omega$ (@thm:zrel-omega-induction) の定義に従います。 $(\omega, 0, s)$ はペアノ システム (@thm:zrel-omega-peano) であり、再帰定理は ZF (@thm:zrel-recursion) に当てはまり、値が指定されたセットに含まれない場合は置換されます。
- $\omega$ の加算と乗算は再帰によって定義され、F1 の規則が適用されます。順序はメンバーシップです: $m \in n$ の場合のみ $m < n$、次に $m \subsetneq n$ (@prop:zrel-order-membership)。自然数の空ではない各セットには最小要素 (@prop:zrel-omega-well-ordered) があります。
- $\mathbb{Z}$ と $\mathbb{Q}$ はペアのセットの商で、$\mathbb{R}$ は $\mathcal{P}(\mathbb{Q})$ のカットのセットです。各番号体系は ZF のセットであり、それぞれの前の番号体系のコピーが含まれています。
- @alg:zrel-pair および @alg:zrel-nat は、ペアと自然数のアッカーマン コードを計算します。 $S(n)$のコードは$c(n) + 2^{c(n)}$です。
- Mathlib では、`ZFSet.pair` は Kuratowski ペア、`ZFSet.prod` と `ZFSet.funs` は $A \times B$ と $B^A$、そして `Ordinal.toZFSet` はそれぞれの自然値をそのフォン ノイマン集合に送信します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $(a, b)$ |クラトフスキーペア $\{\{a\}, \{a, b\}\}$ | |
| $A \times B$ | $(a, b)$ と $a \in A$ および $b \in B$ のペアのセット | |
| $\operatorname{dom} R$ |関係 $R$ | のドメイン|
| $\operatorname{ran} R$ |関係 $R$ | の範囲|
| $R^{-1}$ |関係の逆 $R$ | |
| $S \circ R$ |関係 $R$ と $S$ の構成 | |
| $R \restriction C$ | $R$ の集合 $C$ への制限 | |
| $R[C]$ | $R$ の下に $C$ を設定したイメージ | |
| $A/E$ | $A$ 上の同値関係 $E$ のクラスの集合 | |
| $B^A$ | $A$ から $B$ までの関数のセット | |
| $\prod_{i \in I} A_i$ | $(A_i)_{i \in I}$ファミリの製品 | |
| $S(x)$ |後継品 $x \cup \{x\}$ | |
| $\omega$ |最小帰納集合、ZF | の自然数の集合@sec:zrel-von-neumann |
| $s$ | $\omega$ の後継機能 $n \mapsto S(n)$ | |
