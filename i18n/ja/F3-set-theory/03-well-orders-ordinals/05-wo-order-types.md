---
title: 順序タイプとしての序数
---

順序数は一列に並んでおり、それぞれの順序数は正しい順序になっています。このセクションは、線がすべての整った順序に対してスペースを持っていることを示しています。各整った順序のセットは、正確に 1 つの順順序数の形状を持っています。この本の中で置換公理が実際に機能する最初の場所がその証明です。

## 各ウェルオーダーには順序数があります

::: theorem thm:wo-ordinal-type (各井戸次数は序数と同型です)
それぞれの整然とした集合 $(W, <)$ は、正確に 1 つの順序数と同型です。同型は独特で、各 $a \in W$ を $W_a$ と同型の順序数にマップします。
:::

::: proof
一意性: $W \cong \alpha$ と $W \cong \beta$ の場合、$\alpha \cong \beta$、つまり $\alpha = \beta$ by @prop:wo-ordinal-elements。同型は @prop:wo-iso-unique によってユニークです。

存在。 $D$ を、$W_a$ が何らかの順序数と同型となるような $a \in W$ のセットとする。 $a \in D$ の場合、この順序数は一意です。 $F(a)$と呼んでください。 「$\gamma$ は順序数で、$W_a \cong \gamma$」という式は、$D$ 上の $F$ を定義するため、置き換え (@def:zfc-replacement) することで、画像が
$$ \alpha = \{F(a) : a \in D\} $$
セットです。 $D = W$、$\alpha$ が順序数、$F$ が $W$ の $\alpha$ への同型であることを示します。

*$F$ は増加しており、$D$ は初期セグメントです。* $a \in D$ と $g : W_a \to F(a)$ を同型とし、$b < a$ とします。次に、$g$ は、$W_a$ のセグメントである $W_b$ を、@prop:wo-ordinal-elements による順序数の $g(b)$ である $g(b)$ の下の $F(a)$ のセグメントにマップします。つまり、$b \in D$、および$F(b) = g(b) \in F(a)$です。

*$\alpha$ は順序数です。* その要素は順序数です。これは推移的です。$\delta \in F(a)$ の場合、一部の $b < a$ については $\delta = g(b)$、上記の $g$、および $g(b) = F(b) \in \alpha$ です。 @prop:wo-sup、$\alpha$ は順序数です。

*$D = W$.* 現在、$F$ は $D$ から $\alpha$ への増加写像であり、同型写像です。 $D \ne W$ の場合、@prop:wo-segments-are-wa による $c \in W$ の場合は $D = W_c$。次に、$W_c \cong \alpha$、つまり $c \in D = W_c$ ですが、これは false です。つまり、$D = W$と$W \cong \alpha$です。
:::

::: lean thm:wo-ordinal-type
:::

この証明は、$B$ の代わりにすべての順序数のクラスを使用して、@thm:wo-comparison の証明に従います。クラスは集合ではないため、製品から分割してマッチングを切り出すことはできません。置換によって作業が行われます。値 $F(a)$ が $a$ ごとに 1 つずつセットに収集されます。

ここで交換品をドロップすることはできません。第 10 章では、@ex:wo-first-examples の整順序 $\{0, 1\} \times \omega$ が存在し、それと同型の順序数が存在しない他の公理のモデルを構築します。そのモデルは累積階層のステージ $V_{\omega + \omega}$ です。

## 注文タイプ

::: definition def:wo-order-type (注文タイプ)
整順序セット $W$ の **順序型** は、$W$ と同型の一意の順序数です。 $\operatorname{type}(W)$と書きます。
:::

::: lean def:wo-order-type
:::

定理は一度に 2 つの事実を与えます。まず、2 つの井戸次数は、同じ次数タイプを持つ場合に正確に同型になります。したがって、順序タイプは、有限集合に対する要素の数と同じように、整順序に対して機能します。次に、$W$ の型への同型写像により、$a$ が $\operatorname{type}(W_a)$ にマップされます。したがって、$a, b \in W$ の場合、
$$ a < b \iff \operatorname{type}(W_a) < \operatorname{type}(W_b) . $$ {#eq:wo-typein}
順序数の $\operatorname{type}(W_a)$ は、0 から数えた $W$ 内の $a$ の位置です。有限の適切な順序の場合、これは @alg:wo-check のリスト内の $a$ の位置です。

::: example ex:wo-order-types (注文の種類)
1. $n$ 要素の線形順序は、@ex:wo-isomorphisms によるタイプ $n$ を持ちます。
2. $\operatorname{type}(\mathbb{N}) = \omega$、および$\operatorname{type}(\mathbb{N} \cup \{\infty\}) = \omega + 1 = \omega \cup \{\omega\}$。
3. 辞書順の $\{0, 1\} \times \mathbb{N}$ の型は順序数です。
$$ \omega \cdot 2 = \{0, 1, 2, \dots, \omega, \omega + 1, \omega + 2, \dots\} , $$
ここで、$\omega + n$ は、$\omega$ および $\omega + 0 = \omega$ に続く $n$ 番目の順序数です。点 $(0, n)$ は $n$ に、点 $(1, n)$ は $\omega + n$ に進みます。
4. 辞書編集順の $\mathbb{N} \times \mathbb{N}$ のタイプは、$\omega^2$ と呼ばれます。ポイント $(m, n)$ は順序数 $\omega \cdot m + n$ に移動します。これには $\omega$ の $m$ コピーがあり、その下に $n$ ポイントがあります。
:::

$\omega + 1$、$\omega \cdot 2$、$\omega^2$ という名前は、順序数の算術を示唆しています。第 5 章では、任意の 2 つの順序数の和、積、べき乗を使ってそれを定義しており、そこでは上記の名前が真の方程式になります。この章では、@fig:wo-opening のオーダーの種類の名前にすぎません。

::: pitfall
注文タイプはセットだけでなく注文によっても異なります。通常の順序のセット $\mathbb{N}$ のタイプは $\omega$ です。 0 を最後に移動する $1 < 2 < 3 < \dots < 0$ の順序では、タイプ $\omega + 1$ になります。偶数、奇数の順で、$\omega \cdot 2$ 型となります。 3 つのセットはすべて同じ数の要素を持っています。
:::

## 改めて比較

注文タイプの場合、@thm:wo-comparison は次のようになります: 適切な順序の場合は $A$ および $B$、$\operatorname{type}(A) < \operatorname{type}(B)$、またはタイプが等しい場合、または $\operatorname{type}(A) > \operatorname{type}(B)$。最初のケースは $A \cong B_b$ のケースで、次の $b$ は $\operatorname{type}(A)$ が位置する $B$ の要素です。順序数は直線上の位置であり、各整列順序はそれに沿った最初の一連の位置です。

Lean のライブラリは最初からこの考え方を採用しています。これは順順序数を同型までの整数として定義し、「順順序数は線形順序である」という形で比較定理を証明します。 @sec:wo-lean はステートメントを示します。

::: check chk:wo-order-types
1. 各セットの注文タイプを通常の $\mathbb{Q}$ の順序で指定します: $\{0, 1, 2, 3\}$、$\{1 - 2^{-n} : n \in \mathbb{N}\} \cup \{1\}$、$\{-n : n \in \mathbb{N}\}$。
2. $\{0, 1\} \times \mathbb{N}$ において、$(1, 3)$ より下のセグメントの注文タイプは何ですか?
3. なぜ @thm:wo-ordinal-type の証明を分離するだけでなく置換する必要があるのですか?
:::
