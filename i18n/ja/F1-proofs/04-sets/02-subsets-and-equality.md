---
title: 部分集合と平等性
---

6 の各約数は 12 の約数です。したがって、セット $\{1, 2, 3, 6\}$ はセット $\{1, 2, 3, 4, 6, 12\}$ の中にあります。 2 つのセット間のこの関係は数学で最も一般的な関係であり、独自の名前が付いています。

::: definition def:subset (サブセット)
$A$と$B$をセットとします。セット $A$ は、$A$ の各要素が $B$ の要素である場合、$B$ の **サブセット** であり、$A \subseteq B$ と書かれます。
$$ \text{for all } x, \quad x \in A \implies x \in B . $$
セット $A$ は、$B$ の **適切なサブセット** であり、$A \subseteq B$ および $A \neq B$ の場合は $A \subsetneq B$ と書かれます。
:::

$A$ は $B$ に含まれる、または $B$ には $A$ が含まれるとも言います。 $A$ が $B$ のサブセットではない場合、$A \not\subseteq B$ と書きます。以下にいくつかのサブセットを示します。 $\{1, 2\} \subseteq \{1, 2, 3\}$、インクルージョンは適切です。偶数の整数は、$\mathbb{Z}$ のサブセットを形成します。間隔 $[1, 2]$ は、$[0, 3]$ のサブセットです。 @sec:sets-and-elementsの数のセットがチェーンを形成し、
$$ \mathbb{N} \subseteq \mathbb{Z} \subseteq \mathbb{Q} \subseteq \mathbb{R} , $$
それぞれの包含は適切です: $-2 \in \mathbb{Z}$ ではなく $-2 \notin \mathbb{N}$ など。 @fig:subset-chain はチェーンを描画します。

::: figure fig:subset-chain {fig=f1-subset-chain width=0.8}
番号は$\mathbb{N} \subseteq \mathbb{Z} \subseteq \mathbb{Q} \subseteq \mathbb{R}$を設定します。各数値は、それを含む 4 つのセットの中で最も小さいものに位置します。したがって、$-2$ は整数ですが自然数ではなく、$\tfrac12$ は有理数ですが整数ではありません。 $\sqrt{2}$ と $\pi$ という数字は実数ですが、有理数ではありません。
:::

## 含有物を証明する方法

$A \subseteq B$ の定義は、「すべての $x$、$x \in A$ の場合は $x \in B$」というステートメントです。第 3 章では、そのようなステートメントを証明する方法を説明します。任意の $x$ を取得し、$x \in A$ を仮定して、$x \in B$ を推定します。したがって、$A \subseteq B$ の証明は「Let $x \in A$」という言葉で始まります。次に、$A$ の定義を使用して $x$ について学習し、$B$ の定義を使用して $x \in B$ を表示します。 「$x$は$A$の任意の要素だったので、$A \subseteq B$」という言葉で終わります。

::: example ex:sets-six-even (6の倍数は偶数です)
6 の倍数を $S = \{n \in \mathbb{Z} \mid n = 6k \text{ for some } k \in \mathbb{Z}\}$ とし、偶数の整数を $E = \{n \in \mathbb{Z} \mid n = 2m \text{ for some } m \in \mathbb{Z}\}$ とします。 $S \subseteq E$を証明します。

$n \in S$ にしましょう。次に、整数 $k$ の場合は $n = 6k$ です。したがって、$n = 2(3k)$ および $3k$ は整数です。 $m = 3k$ を例に挙げると、次に $n = 2m$、つまり $n \in E$ になります。 $n$は$S$の任意の要素だったので、$S \subseteq E$。
:::

$A \not\subseteq B$ を示すには、第 2 章のように「for all」を否定します。$x$ と $x \in A$ および $x \notin B$ があります。このような要素は 1 つあれば十分です。反例です。たとえば、$E \not\subseteq S$ は、$2 \in E$ と $2 \notin S$ であるため、整数 $k$ には $6k = 2$ がありません。

::: proposition prop:sets-subset-basics (サブセットに関する最初の事実)
$A$、$B$、$C$をセットとします。

1. $\varnothing \subseteq A$。
2. $A \subseteq A$。
3. $A \subseteq B$ と $B \subseteq C$ の場合は、$A \subseteq C$。
:::

::: proof
1. すべての $x$ について、$x \in \varnothing$ の場合は $x \in A$ を表示する必要があります。仮説 $x \in \varnothing$ は、各 $x$ に対して偽です。偽仮説の含意は真です (第 1 章)。したがって、このステートメントは成り立ちます。それは空虚に成り立つと言います。
2. $x \in A$の場合は$x \in A$。
3. $x \in A$ にしましょう。 $A \subseteq B$、$x \in B$以降。 $B \subseteq C$、$x \in C$以降。つまり$A \subseteq C$。
:::

::: pitfall pit:sets-in-versus-subset
記号 $\in$ と $\subseteq$ は異なり、これらを混同することは、セットに関する最も一般的なエラーです。 $\in$ の左側にはオブジェクトが立っており、$\subseteq$ の左側にはセットが立っています。 $A = \{1, 2\}$ の場合: $1 \in A$ と $\{1\} \subseteq A$ は true ですが、$A$ の要素は数値 1 と 2 であり、集合 $\{1\}$ ではないため、$\{1\} \in A$ は false になります。 $B = \{1, \{1\}\}$ の場合、2 つの異なる理由から、$\{1\} \in B$ と $\{1\} \subseteq B$ の両方が true になります。
:::

## 集合の等価性

セットはその要素によって固定され、他には何も固定されません。これが集合論の第一法則であり、これが平等の意味であると考えられます。 2 つのセット $A$ と $B$ は、同じ要素を持つ場合、つまり、すべての $x$ に対して $x \in A \iff x \in B$ の場合、等しくなります。ルールは拡張性の公理です。それは、集合はその拡張、つまり集合が保持するオブジェクトのみに依存し、それを説明する言葉には依存しない、と述べています。したがって、$\{x \in \mathbb{R} \mid x^2 - 5x + 6 = 0\}$ と $\{2, 3\}$ は、異なる方法で説明しましたが、同じセットです。

::: proposition prop:extensionality (2 つの包含による平等)
$A$ および $B$、$A = B$ のセットの場合は、$A \subseteq B$ および $B \subseteq A$ の場合に限ります。
:::

::: proof
平等の法則により、$A = B$ はすべての $x$ に対して $x \in A \iff x \in B$ を意味します。二重条件 $P \iff Q$ は、$P \implies Q$ と $Q \implies P$ の両方が true の場合にのみ true になります (第 1 章)。したがって、$A = B$ は、すべての $x$、$x \in A \implies x \in B$、およびすべての $x$、$x \in B \implies x \in A$ を意味します。これら 2 つのステートメントは、$A \subseteq B$ と $B \subseteq A$ です。
:::

::: lean prop:extensionality
:::

$A = B$ を証明するには、2 つの包含を証明します。$A$ の要素を取得して、それが $B$ にあることを示し、次に、$B$ の要素を取得して、それが $A$ にあることを示します。数学者はこの方法を二重包含、または要素追跡と呼んでいます。

2 つの結果が同時に起こります。まず、順序と繰り返しによってセット ($\{1, 2, 3\} = \{3, 1, 1, 2\}$) が変更されることはありません。これは、各セットが他のセットのサブセットであるためです。第二に、空のセットは 1 つだけです。 $E$ と $E'$ が両方とも要素のないセットの場合、@prop:sets-subset-basics のパート 1 による $E \subseteq E'$ と $E' \subseteq E$、つまり $E = E'$ になります。また、$A \subsetneq B$ は、$A \subseteq B$ および $B$ の一部の要素が $A$ にない場合に正確に当てはまります。

::: example ex:sets-interval-equality (間隔に等しいセット)
$\{x \in \mathbb{R} \mid x^2 - 3x + 2 < 0\} = (1, 2)$ を証明します。左側の $L$ を呼び出します。 $x^2 - 3x + 2 = (x - 1)(x - 2)$ に注意してください。

まずは$L \subseteq (1, 2)$。 $x \in L$ とすれば、$(x - 1)(x - 2) < 0$ になります。 2 つの実数の積が負になるのは、一方の因数が正で、もう一方の因数が負の場合のみです。 $x - 1 > x - 2$ なので、プラスの係数は $x - 1$、マイナスの係数は $x - 2$ になります。つまり、$x > 1$ と $x < 2$、つまり $x \in (1, 2)$ です。

次は$(1, 2) \subseteq L$。 $x \in (1, 2)$にしましょう。次に、$x - 1 > 0$ と $x - 2 < 0$、つまり $(x - 1)(x - 2) < 0$、そして $x \in L$ となります。 @prop:extensionality、$L = (1, 2)$ による。
:::

1 つの包含のみをチェックする集合の等価性の証明は完全ではなく、欠けている半分が偽である可能性があります。セット $\{x \in \mathbb{R} \mid x^2 < 4\}$ は $(-3, 3)$ のサブセットですが、2 つのセットは等しくありません。

::: check chk:sets-subsets
1. これらのうちどれが真実ですか? $\varnothing \subseteq \{1\}$; $\varnothing \in \{1\}$; $\{2\} \subseteq \{1, \{2\}\}$; $\{2\} \in \{1, \{2\}\}$; $[0, 1] \subseteq (0, 2)$。
2. $\{n \in \mathbb{Z} \mid n = 4k \text{ for some } k \in \mathbb{Z}\} \subseteq \{n \in \mathbb{Z} \mid n \text{ is even}\}$ を証明し、包含が適切であることを示します。
3. $\{a, b\}$ のすべてのサブセットをリストします。
:::
