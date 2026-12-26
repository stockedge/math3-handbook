---
title: 概要
---

- セットとは、オブジェクトとその要素のコレクションです。 $x \in A$ は、$x$ が $A$ (@def:set) の要素であることを示します。 $\{x \in A \mid P(x)\}$ のように、要素のリストまたはプロパティによってセットを指定します。空のセット $\varnothing$ には要素がありません。
- $A$ の各要素が $B$ (@def:subset) にある場合は、$A \subseteq B$。それを証明するには、任意の $x \in A$ を取得し、$x \in B$ を表示します。 $B$ の外側の $A$ の 1 つの要素がこれを反証します。空のセットは、すべてのセットのサブセットです。
- 2 つのセットは、同じ要素を持つ場合は等しいです。したがって、$A \subseteq B$ および $B \subseteq A$ (@prop:extensionality) のときは $A = B$ となり、順序と繰り返しはセットを変更しません。
- 和集合 $A \cup B$、積 $A \cap B$、差分 $A \setminus B$ は、「or」、「and」、および「and not」に一致します。補品 $A^{c}$ は、ユニバーサル セット $U$ の $U \setminus A$ です。ベン図ではそれらを領域として描画します。
- 集合の法則は、論理の法則、つまり交換法則、結合法則、および分配法則 (@prop:distributive-sets) とド モルガンの法則 (@thm:de-morgan-sets) に由来します。要素追跡または二条件式の連鎖によってそれらを証明します。反例は偽法を反証します。
- ファミリ $(A_i)_{i \in I}$ の和集合は、一部の $A_i$ の要素を保持し、その交差部分はすべての $A_i$ の要素を保持します。間隔の場合は、$\bigcup_{n \geq 2} (\tfrac1n, 1] = (0, 1]$ および $\bigcap_{n \geq 1} (0, \tfrac1n) = \varnothing$。
- 冪集合 $\mathcal{P}(A)$ は、$A$ のサブセットのセットです。 $n$ 要素を含むセットには $2^n$ サブセットがあります。デカルト積 $A \times B$ は、順序ペア $(a, b)$ および $\lvert A \times B \rvert = \lvert A \rvert \cdot \lvert B \rvert$ のセットです。
- すべてのプロパティがセットを提供するわけではありません。$x$ と $x \notin x$ (@thm:russell) のセットを正確に保持するセットはありません。 Zermelo の公理のように、持っているセット $A$ 内でのみ $\{x \in A \mid P(x)\}$ を形成するか、Lean のように各オブジェクトに型を与えます。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\in$ |は、$x \in A$ | の要素です。 |
| $\notin$ | $x \notin A$ | のように、 は の要素ではありません。 |
| $\{x \in A \mid P(x)\}$ |プロパティ $P$ を持つ $A$ の要素 $x$ のセット | |
| $\varnothing$ |空のセット、要素のないセット | @sec:sets-and-elements |
| $\lvert A \rvert$ |有限集合の要素の数 $A$ | |
| $\subseteq$ |は、$A$ の各要素が $B$ にある場合の $A \subseteq B$ のように、のサブセットです。 |
| $\subsetneq$ |は、$A \subsetneq B$ | のような、適切なサブセットです。 |
| $A \cup B$ | $A$ と $B$ の結合 | |
| $A \cap B$ | $A$ と $B$ の交差点 | |
| $A \setminus B$ | $A$ と $B$ の違い、$B$ にはない $A$ の要素 | @sec:set-operations |
| $A^{c}$ |ユニバーサル セットの $A$ の補数 | |
| $\bigcup_{i} A_i$ |セットのインデックス付きファミリーの和集合 | @sec:indexed-families |
| $\bigcap_{i} A_i$ |セットのインデックス付きファミリーの共通部分 | @sec:indexed-families |
| $\mathcal{P}(A)$ | $A$ のべき集合、その部分集合の集合 | |
| $A \times B$ | $A$ と $B$ のデカルト積、順序付きペアのセット | |
