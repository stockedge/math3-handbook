---
title: 家族の結合と製品
---

2 つの基数の和と積は、どの基数の族にも適用されます。家族の合計は素結合のサイズであり、積は集合の積のサイズです。このセクションでは、それらを使用して共用体のサイズを制限し、選択した公理がどこに入るのかを示します。

## 家族の和と積

第 2 章と同様に、$(\kappa_i)_{i \in I}$ を基数のファミリーとし、セット $I$ によってインデックス付けします。

::: definition def:crd-family-sum (家族の和と積)
枢機卿の族 $(\kappa_i)_{i \in I}$ の和と積は次のようになります。

$$
\sum_{i \in I} \kappa_i = \Bigl|\bigcup_{i \in I} \kappa_i \times \{i\}\Bigr|、\qquad \prod_{i \in I} \kappa_i = \Bigl|\prod_{i \in I} \kappa_i\Bigr|。
$$

右側の製品では、$\prod_{i \in I} \kappa_i$ は、$I$ 上の関数 $f$ と、各 $i$ の $f(i) \in \kappa_i$ のセットです。
:::

::: lean def:crd-family-sum
:::

$I = \{0, 1\}$ の場合、これらは $\kappa_0 + \kappa_1$ および $\kappa_0 \cdot \kappa_1$ です。各 $\kappa_i$ が同じ基数 $\kappa$ である場合、合計は $|I \times \kappa| = |I| \cdot \kappa$ となり、積は $\kappa^{|I|}$ になります。空でない集合の集合の積は、選択公理 @def:zfc-choice によれば空ではありません。したがって、非ゼロ基数の積は非ゼロになります。

::: proposition prop:crd-sum-sup (合計の大きさ)
$(\kappa_i)_{i \in I}$ を、$I$ または $\kappa_i$ 無限を持つ非ゼロ基数の族とする。 $\kappa = \sup_{i \in I} \kappa_i$にしましょう。それから

$$
\sum_{i \in I} \kappa_i = |I| \cdot \kappa = \max(|I|, \kappa)。
$$
:::

::: proof
各 $\kappa_i \times \{i\}$ は $\kappa \times I$ のサブセットであるため、合計は最大 $|I| \cdot \kappa$ になります。他の方向では、合計は少なくとも $|I|$、射出 $i \mapsto (0, i)$、および少なくとも各 $\kappa_i$ になります。したがって、各 $i$ に対して少なくとも $\max(|I|, \kappa_i)$ になります。枢機卿の集合の最高位は枢機卿です。これは集合の最大の要素、または無限に多くのアレフの最高値であり、@prop:crd-alephs によるアレフです。したがって、合計は少なくとも $\max(|I|, \kappa)$ になります。 @prop:crd-max、$\max(|I|, \kappa) = |I| \cdot \kappa$ による。
:::

::: lean prop:crd-sum-sup
:::

## 組合の規模

結合は素である必要はなく、素の結合より小さいもののみ可能です。この証明には選択公理が必要です。

::: theorem thm:crd-union-bound (結合結合)
$(A_i)_{i \in I}$ をセットのファミリーとし、各 $i \in I$ に $|A_i| \le \kappa$ を指定します。それから

$$
\Bigl|\bigcup_{i \in I} A_i\Bigr| \le |I| \cdot \カッパ。
$$
:::

::: proof
空のセット $A_i$ を削除します。これは何も追加しません。各 $i$ について、$\kappa$ から $A_i$ へのマップのセット $S_i$ は、$0 < |A_i| \le \kappa$ のように空ではありません。選択公理により、各 $i$ に対して $f_i \in S_i$ を伴う関数 $i \mapsto f_i$ が存在します。

マップ $F(i, \xi) = f_i(\xi)$ は、$I \times \kappa$ をユニオン $U$ に送信します。 $I \times \kappa$ で適切な順序で、各 $u \in U$ を $F(p) = u$ との最小ペアの $p$ に送信します。 $U$ から $I \times \kappa$ へのこのマップは単射的であるため、$|U| \le |I \times \kappa| = |I| \cdot \kappa$ になります。
:::

::: lean thm:crd-union-bound
:::

@fig:crd-union-bound は、可算数の可算セットの証明を描画します。選択は最初のステップにあります。各 $A_i$ には多くの列挙があり、定理では $i$ ごとに一度に 1 つが必要です。 F1は@prop:card-countable-unionでも同じ選択をし、@rem:card-axiom-of-choiceはそれを指摘した。やむを得ず、ZF は可算格 [@jech2003] を証明しません。第 7 章では、Zorn の補題を使用して定理を再度証明します。

::: figure fig:crd-union-bound {fig=f3-crd-union-bound width=0.6}
可算数の可算集合をグリッドとして結合したもの。行 $n$ には、集合 $A_n$ が列挙 $f_n$ によってリストされ、行 $n$ および列 $k$ のドットは $f_n(k)$ です。リングは選択が必要なステップを示しています。各行に対して 1 つの列挙型 $f_n$ が一度に固定されます。
:::

## 枢機卿 $\aleph_\omega$

アレフ $\aleph_0 < \aleph_1 < \aleph_2 < \dots$ は、@def:crd-aleph のケース 3 により、最高値 $\aleph_\omega$ を持ちます。セットとして、$\omega_\omega$ は、$n < \omega$ のセット $\omega_n$ の和集合です。したがって、サイズ $\aleph_\omega$ のセットは、数えられるほど多くの小さなセットの結合です。

@prop:crd-sum-sup、$\sum_{n < \omega} \aleph_n = \aleph_0 \cdot \aleph_\omega = \aleph_\omega$ による。有限の $n \ge 1$ を持つ $\aleph_n$ にはこの特性はありません。 $\aleph_{n + 1}$ が最大 $\aleph_n$ のサイズの可算多数の集合の和集合である場合、和集合境界は最大 $\aleph_0 \cdot \aleph_n = \aleph_n$ のサイズを与えますが、これは false です。第 8 章では、この違いに名前を付けています。基数 $\aleph_{n + 1}$ は正規であり、$\aleph_\omega$ は特異であり、共同ファイナリティは $\aleph_0$ です。

::: example ex:crd-product-naturals (自然数の積)
積 $\prod_{n \ge 1} n = 1 \cdot 2 \cdot 3 \cdots$ は、シーケンス $(a_1, a_2, \dots)$ と $a_n < n$ のセットのサイズです。 $n = 2$ 以降の各因子は少なくとも $2$ であるため、積は少なくとも $\prod_{n \ge 2} 2 = 2^{\aleph_0}$ になります。各因子は最大 $\aleph_0$ であるため、積は最大 $\aleph_0^{\aleph_0} = 2^{\aleph_0}$ になります。したがって、$\mathfrak{c}$になります。
:::

::: check chk:crd-sums-products
1. $\sum_{n < \omega} n$ と $\sum_{n < \omega} \aleph_1$ を計算します。
2. @thm:crd-union-bound の証明では選択公理がどこで使用されますか?
3. $\prod_{n < \omega} 2 = 2^{\aleph_0}$ を表示します。
:::
