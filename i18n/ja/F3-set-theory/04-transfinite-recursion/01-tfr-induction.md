---
title: 超限誘導
---

$\mathbb{N}$ (@thm:strong-induction) の強力な帰納法は、次のように述べています。あるプロパティが $n$ より下のすべての数値に対して成立するたびに $n$ に対して成立する場合、そのプロパティはすべての $n$ に対して成立します。この証明では、空ではない自然数の各集合が最小要素を持つことのみを使用します。各井戸次数にはこの特性があるため、同じ証明が各井戸次数とすべての順序数のクラスに対して機能します。

## 秩序ある誘導

適切な順序の $(W, <)$ および $a \in W$ の場合、セグメント $W_a = \{x \in W : x < a\}$ は、@def:wo-initial-segment と同様に、$a$ より下の点のセットです。

::: theorem thm:tfr-induction (超限誘導)
1. $(W, <)$ を順序どおりとし、$A \subseteq W$ とします。各 $a \in W$ について、$W_a \subseteq A$ の場合は $a \in A$ であるとします。続いて$A = W$。
2. $\varphi(x)$を式とします。各順序数 $\alpha$ について、すべての $\beta < \alpha$ に対して $\varphi(\beta)$ が成立する場合、$\varphi(\alpha)$ が成立するとします。次に、各順序数 $\alpha$ に対して $\varphi(\alpha)$ が成り立ちます。
:::

::: proof
1. $A \ne W$ と仮定します。この場合、$W \setminus A$ は $W$ の空ではないサブセットであり、最小要素 $a$ を持ちます。各 $x < a$ は $A$ にあり、$a$ が最小であるため、$W_a \subseteq A$ になります。この仮説では $a \in A$ という矛盾が生じます。
2. ある順序数の $\gamma$ に対して $\varphi(\gamma)$ が失敗するとします。分離すると$S = \{\beta \in \gamma + 1 : \neg \varphi(\beta)\}$がセットになります。これは、$\gamma \in S$ のような空ではない順序数のセットであるため、最小要素 $\alpha$ × @prop:wo-sup を持ちます。各 $\beta < \alpha$ は $\gamma + 1$ にあり、$S$ には含まれないため、$\varphi(\beta)$ が成立します。この仮説では $\varphi(\alpha)$ という矛盾が生じます。
:::

::: lean thm:tfr-induction
:::

定理の原理は **超有限帰納法 ** です。仮説は帰納ステップであり、個別の基本ケースはありません。 $W$ の最小点 $a$ の場合、セグメント $W_a$ は空であるため、$a$ のステップでは、助けを借りずに $a \in A$ を証明するように求められます。

パート 2 は、集合ではないすべての順序数のクラス (@thm:wo-burali-forti) に関するステートメントです。つまり、これはスキーマです。つまり、式 $\varphi$ ごとに 1 つの定理です。すべての反例のクラスが集合である必要はないため、証明は最小の反例を見つけるために集合 $\gamma + 1$ に移動します。

## 3つのケース

実際には、$\alpha$ のステップは、各順序数が $0$、後続または制限 (@prop:wo-three-kinds) であるため、3 つのケースに分割されます。

::: proposition prop:tfr-induction-three (3つのケースによる誘導)
$\varphi(x)$を式とします。次のように仮定します。
1. $\varphi(0)$ が成立します。
2. 各順序数 $\alpha$ について、$\varphi(\alpha)$ は $\varphi(\alpha + 1)$ を意味します。
3. 各限界順序 $\lambda$ について、$\varphi(\beta)$ がすべての $\beta < \lambda$ に対して成立する場合、$\varphi(\lambda)$ が成立します。

この場合、$\varphi(\alpha)$ は各順序数 $\alpha$ に対して成立します。
:::

::: proof
@thm:tfr-induction の仮説を検証します。 $\alpha$ を、すべての $\beta < \alpha$ に対する $\varphi(\beta)$ の順序数とします。 $\alpha = 0$ の場合、$\varphi(\alpha)$ は 1 で成立します。$\alpha = \beta + 1$ の場合、$\beta < \alpha$ であるため、$\varphi(\beta)$ が成立し、2 により $\varphi(\alpha)$ が得られます。 $\alpha$ が制限の場合、3 は $\varphi(\alpha)$ になります。
:::

::: lean prop:tfr-induction-three
:::

::: example ex:tfr-increasing (マップが増えていくと上がる)
$f$ を順序数から順序数へ厳密に増加するクラス関数とします。$\alpha < \beta$ は $f(\alpha) < f(\beta)$ を意味します。次に、各順序数 $\alpha$ に対して $\alpha \le f(\alpha)$ になります。 @thm:tfr-inductionで証明します。それぞれの $\beta < \alpha$ に $\beta \le f(\beta)$ があるとします。 $\beta < \alpha$ の場合、$\beta \le f(\beta) < f(\alpha)$ が得られます。したがって、$\alpha$ の各要素は $f(\alpha)$、つまり $\alpha \subseteq f(\alpha)$ および $\alpha \le f(\alpha)$ の下にあります。これはすべての順序数のクラスの @lem:wo-increasing であり、セクション 4.5 で使用されます。
:::

::: pitfall
極限ケースを忘れないでください。 $\varphi(\alpha)$ が $\alpha$ が有限であるとします。この場合、$\varphi(0)$ が成立し、$\varphi(\alpha)$ は $\varphi(\alpha + 1)$ を意味します。しかし、$\varphi(\omega)$ は失敗します。ケース 1 とケース 2 はそれぞれの自然数に達し、ケース 3 のみが $\omega$ を超えるステートメントを運びます。
:::

## 誘導には秩序が必要

パート 1 の証明では、$W$ の空でない各サブセットには最小の要素があるという 1 つの事実が使用されます。それがなければ原則は成り立ちません。 $\mathbb{Z}$ の順序で、$A = \emptyset$ にします。各 $a \in \mathbb{Z}$ について、$a$ より下の整数のセットは $A$ のサブセットではないため、仮説は各 $a$ に当てはまります。しかし、$A \ne \mathbb{Z}$。次のセクションでは、線形順序が必要ないことを示します。空ではない各サブセット内の最小限の要素で十分です。

::: check chk:tfr-induction
1. $W = \omega + 1$ にしましょう。 $W$ のどの要素 $a$ が $W_a = \emptyset$ を持っていますか? $W_a = \omega$があるのはどれですか？
2. $F$ を $F(\alpha) = \bigcup \{F(\beta) + 1 : \beta < \alpha\}$ の順序数のクラス関数とします。 $F(\alpha) = \alpha$を帰納法で証明してください。
3. @thm:tfr-induction のパート 2 の証明で分離が使用されているのはどこですか?すべての反例のクラスを取り上げないのはなぜですか?
:::
