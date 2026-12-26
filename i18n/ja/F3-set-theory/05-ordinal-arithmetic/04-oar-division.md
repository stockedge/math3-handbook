---
title: 引き算と割り算
---

加算と乗算は可換ではないため、減算と除算には両面があります。左側では自然数と同様に機能します。右側では失敗します。このセクションでは、次のセクションの正規形に必要な左の形式を証明します。

## 左の減算と除算

::: theorem thm:oar-division (引き算と割り算)
$\alpha$ と $\gamma$ を順序数とします。

1. $\alpha \le \gamma$ の場合、$\alpha + \beta = \gamma$ を持つ順序数 $\beta$ が 1 つだけ存在します。
2. $\beta > 0$ の場合、順序数 $q$ と順序数 $r$ が 1 つずつ存在します。

$$
\alpha = \beta \cdot q + r \quad \text{and} \quad r < \beta 。
$$ {#eq:オールディビジョン}
:::

::: proof
1. $\gamma$の順番で$D = \{\xi : \alpha \le \xi < \gamma\}$とし、$\beta = \operatorname{type}(D)$とします。集合 $\gamma$ は、$\alpha$ の後に $D$ が続くため、$\alpha \oplus D$、および @prop:oar-add-type による $\gamma = \alpha + \beta$ と同型です。同じく$\alpha + \beta' = \gamma$なら左キャンセルで$\beta' = \beta$、@prop:oar-add-lawsのパート4。
2. $S = \{\xi : \beta \cdot \xi \le \alpha\}$ にしましょう。 $0$が含まれています。 $\beta \ge 1$ として、@prop:oar-mul-laws のパート 6 は $\xi = 1 \cdot \xi \le \beta \cdot \xi$ を与えるため、$S$ の各要素は最大でも $\alpha$ であり、$S$ はセットです。 $q = \sup S$にしましょう。 @prop:oar-mul-laws、$\beta \cdot q = \sup \{\beta \cdot \xi : \xi \in S\} \le \alpha$のパート8により、$q \in S$と$q$が$S$の最大の要素です。パート 1 には、$r$ と $\beta \cdot q + r = \alpha$ があります。 $r \ge \beta$ の場合は、$\alpha \ge \beta \cdot q + \beta = \beta \cdot (q + 1)$、$q + 1 \in S$ になります。これは false です。つまり$r < \beta$。

一意性を考慮して、$\beta \cdot q + r = \beta \cdot q' + r'$ を $r, r' < \beta$ とし、$q < q'$ とします。次に、$q + 1 \le q'$、そして

$$
\beta \cdot q' + r' \ge \beta \cdot (q + 1) = \beta \cdot q + \beta > \beta \cdot q + r 、
$$

@prop:oar-mul-laws のパート 3 と 4、および @prop:oar-add-laws のパート 3 と 6 によって。これは矛盾です。つまり$q = q'$、そして左キャンセルによる$r = r'$。
:::

::: lean thm:oar-division
:::

パート 1 の $\beta$ を $\gamma - \alpha$ と書き、$\alpha$ を $\beta$ で割った商と余りを $q$ と $r$ と呼びます。 Mathlib はそれらを $\alpha / \beta$ および $\alpha \mathbin{\%} \beta$ と書き込みます。

::: example ex:oar-division (部門)
1. $\alpha = \omega^2 + \omega \cdot 3 + 5$ を $\omega$ で割ります。左の分配係数 $\omega \cdot (\omega + 3) = \omega^2 + \omega \cdot 3$ により、商 $\omega + 3$ と余り $5 < \omega$ を持つ $\alpha = \omega \cdot (\omega + 3) + 5$ となります。
2. $\omega^2 + 5$ を $\omega \cdot 2$ で割ります。ここでは$\omega \cdot 2 \cdot \omega = \omega \cdot (2 \cdot \omega) = \omega^2$なので、商は$\omega$、余りは$5$となります。
3. 左側の減算: $\omega \cdot 2 - \omega = \omega$、および $(\omega + 5) - 3 = \omega + 5$ ($3 + (\omega + 5) = \omega + 5$ 以降)。
:::

## 右側は失敗します

右の減算は $\xi + \alpha = \gamma$ で $\xi$ を求めます。 $\alpha = 1$ および $\gamma = \omega$ に対する解決策はありません。通常の $\xi + 1$ が後継であり、$\omega$ が制限です。右部門は $\xi \cdot \beta = \alpha$ で $\xi$ を要求します。 $\beta = 2$ および $\alpha = \omega$ には何もありません。$\xi$ が 1 の場合、$\xi \cdot 2 = \xi + \xi$ は自然数であり、$\xi \ge \omega$ の場合、少なくとも $\omega \cdot 2$ です。例のパート 3 では、自然数とのもう 1 つの違いを示しています。$(\omega + 5) - 3$ は $\omega + 5$ より小さくありません。

::: check chk:oar-division
1. $\omega \cdot 7 + 4$ の $\omega \cdot 2$ と、$\omega^3$ の商と余りを $\omega + 1$ で求めます。
2. $\omega^2 - \omega$ と $(\omega^2 + \omega) - \omega^2$ を計算します。
3. $\xi + \omega = \omega^2$ を含む順序数 $\xi$ はありますか? $\xi + 1 = \omega^2$のものはありますか？
:::
