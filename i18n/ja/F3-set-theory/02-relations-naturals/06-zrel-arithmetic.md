---
title: オメガの算術と順序
---

再帰定理を使用して、第 11 章の F1 が Peano システムで行ったように、$\omega$ での加算と乗算を定義します。次に、F1 がペアノの公理から証明した算術規則は、同じ証明で $\omega$ にも当てはまります。このセクションの新しい事実は、順序に関するものです。フォン ノイマン自然数の場合、$m < n$ は $m \in n$ を意味します。

## 加算と乗算

$m \in \omega$を修正。 $X = \omega$、$a = m$、$g = s$ を使用した再帰定理により、関数 $n \mapsto m + n$ が得られます。
$$ m + 0 = m, \qquad m + S(n) = S(m + n) . $$
$a = 0$ と $g(x) = x + m$ を使用して 2 番目に使用すると、$n \mapsto m \cdot n$ が得られます。
$$ m \cdot 0 = 0, \qquad m \cdot S(n) = m \cdot n + m . $$
各 $m$ に対して定理を 1 回使用すると、各 $m$ の関数が得られます。加算を 1 つの関数 $\omega \times \omega \to \omega$ として取得するには、これらの関数を集めます。集合$\{((m, n), m + n) : m, n \in \omega\}$は、「$n$の値が$k$である$m$の近似がある」という式で、$(\omega \times \omega) \times \omega$から分離によって切り出されます。

::: example ex:zrel-two-plus-two (2 + 2 = 4 セット)
$1 = S(0)$ および $2 = S(1)$ 以降:
$$ 2 + 2 = 2 + S(1) = S(2 + 1) = S(2 + S(0)) = S(S(2 + 0)) = S(S(2)) = S(3) = 4 . $$
各ステップは、加算の 2 つの規則のうちの 1 つです。セットとしては、$S(S(2)) = \{0, 1, 2, 3\}$、@fig:zrel-openingのセットです。
:::

F1 は、ペアノの公理から、加算と乗算が結合的かつ可換であること、乗算が加算に対して分散すること、およびキャンセルが成り立つことを証明しました (@prop:nat-add-comm、@prop:nq-add-cancel、@prop:nq-mul-rules)。これらの証明はペアノ公理と 2 つの再帰のみを使用するため、@thm:zrel-omega-peano により、$\omega$ に関する証明になります。私たちはそれらを繰り返しません。

## 注文は会員制です

F1 は、$m \le n$ を一部の $k$ の $n = m + k$ を意味し、$m < n$ を $m \le n$ および $m \ne n$ (@def:nq-nat-order) を意味すると定義しました。フォン・ノイマン自然現象については、より短い説明があります。

::: proposition prop:zrel-order-membership (注文とメンバーシップ)
すべての $m, n \in \omega$:

1. $m \in n$ の場合に限り、$m < n$。
2. $m \in n$の場合は$m \subsetneq n$。

したがって、それぞれのナチュラルは、その下のナチュラルのセット $n = \{m \in \omega : m < n\}$ になります。
:::

::: proof
まず、$m < n$ または $m = n$ の場合に限り、$m < S(n)$ であることを示します。 $m < S(n)$ の場合は、$S(n) = m + k$ と $k \ne 0$。 @ex:zrel-zero-or-successor、一部の $j$ の場合は $k = S(j)$、つまり $s$ は単射なので、$S(n) = m + S(j) = S(m + j)$ と $n = m + j$。ということで$m \le n$。逆に、$m \le n$の場合は、$n = m + j$と$S(n) = m + S(j)$となるので、$m \le S(n)$となります。また、$m = m + S(j)$ をキャンセルすると $S(j) = 0$ が与えられるため、$m \ne S(n)$ になります。

ここで、パート 1 を $n$ の帰納法によって証明します。 $A$ を $n \in \omega$ のセットとし、すべての $m \in \omega$ について、$m \in n$ のときに $m < n$ が正確に成立するようにします。次に、$0 \in A$: $m$ には $m < 0$ はなく、$m$ は $0 = \emptyset$ にはありません。 $n \in A$と$m \in \omega$としましょう。それから
$$ m < S(n) \iff m < n \text{ or } m = n \iff m \in n \text{ or } m = n \iff m \in S(n) . $$
つまり、$S(n) \in A$、$A = \omega$ by @thm:zrel-omega-induction。

パート 2 については、$m \in n$ とします。 $n$ は推移的であるため、$m \subseteq n$ になります。そして、$m \in m$ は false (@thm:zfc-no-self-member) であるため、$m \ne n$ になります。つまり$m \subsetneq n$。
:::

::: lean prop:zrel-order-membership
:::

パート 2 の逆も当てはまります。自然の場合、$m \subsetneq n$ は $m \in n$ を意味します。その証明にはさらに注意が必要であり、@exr:zrel-subset-member はそれを求めています。これにより、$m < n$、$m \in n$、$m \subsetneq n$ の 3 つのリレーションが $\omega$ に一致します。したがって、セットからの順序を読み取ることができます: $3 = \{0, 1, 2\}$ から $1 \in 3$、そして $\{0\} \subsetneq \{0, 1, 2\}$。

## オメガは整然としています

F1 は、空ではない自然数の各集合が最小要素 (@thm:well-ordering) を持つことを証明しました。 $\omega$ の場合、基礎の公理によって簡単な証明が得られます。

::: proposition prop:zrel-omega-well-ordered (オメガはメンバーシップでよく注文されています)
$\omega$ の空ではない各サブセット $X$ には、最小要素、つまり、各 $k \in X$ の $m \le k$ を含む $m \in X$ があります。
:::

::: proof
基礎公理 (@def:zfc-foundation) により、$X$ は $m \cap X = \emptyset$ を持つ要素 $m$ を持ちます。 $k \in X$にしましょう。 $k < m$の場合、$k \in m$×@prop:zrel-order-membershipなので、$k \in m \cap X$となり、空になります。したがって、$k < m$ は false であり、$\omega$ の順序は合計 (F1、@prop:nq-nat-order) であるため、$m \le k$ になります。
:::

::: lean prop:zrel-omega-well-ordered
:::

したがって、$\omega$ と $\in$ は整った順序のセット、つまり空ではない各サブセットが最小の要素を持つ合計順序です。第 3 章では、$\in$ によって順序付けされた推移的な集合を順序数と呼び、各自然数と $\omega$ 自体も順序数となります。これらは最初の順順序数であり、$\omega$ は自然数ではない最小順順序数です。

::: check chk:zrel-arithmetic
1. 2 つの乗算ルールを使用して、$2 \cdot 2$ を段階的に計算します。
2. @prop:zrel-order-membership を使用して、$2 \in 4$ か $4 \in 2$ かを決定します。
3. @prop:zrel-omega-well-ordered の証明で、基礎は $X = \{2, 3, 5\}$ のどの要素を与えますか?
:::
