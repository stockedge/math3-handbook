---
title: 構成
---

$x = 3$ の $(2x + 1)^2$ を計算するには、まず $2 \cdot 3 + 1 = 7$ を計算し、次に $7^2 = 49$ を 2 乗します。 1 つの関数を適用してから、その結果に 2 つ目の関数を適用します。このセクションでは、この操作に名前を付け、その第一法則を証明します。

## 2 つの機能の複合

::: definition def:composition (構成)
$f \colon A \to B$ と $g \colon B \to C$ とします。 $g$ と $f$ の **合成** は関数です
$$ g \circ f \colon A \to C, \qquad (g \circ f)(a) = g(f(a)) . $$
$g \circ f$は「$f$後の$g$」と読みます。
:::

ルール $a \mapsto g(f(a))$ は、$A$ から $C$ への関数です。各 $a$ は 1 つの $f(a) \in B$ を与え、この要素は 1 つの $g(f(a)) \in C$ を与えます。 $f$ のコドメインは、$g$ が $f$ の各値を取得できるように、$g$ のドメイン、または少なくともそのサブセットである必要があります。最初は文字の順序に驚かれるかもしれません。 $g \circ f$ では、関数 $f$ が最初に動作します。これは、関数 $f$ が $g(f(a))$ の引数の隣にあるためです。

@fig:composition-chain は、コンポジットを矢印の図として示します。パート (a) では、$f$ の矢印に従い、次に $g$ の矢印に従います。パート (b) では、複合には 2 つのステップのパスごとに 1 つの矢印があります。

::: figure fig:composition-chain {fig=f1-composition-chain width=0.95}
(a) $A = \{1, 2, 3\}$ から $B = \{p, q, r, s\}$ までの関数 $f$ と、$B$ から $C = \{x, y\}$ までの関数 $g$。 (b) $A$ から $C$ までの複合 $g \circ f$。たとえば、$1 \mapsto p \mapsto y$ なので、$(g \circ f)(1) = y$ となります。
:::

::: example ex:fun-compose-formulas (順序が重要です)
$f, g \colon \mathbb{R} \to \mathbb{R}$ を $f(x) = 2x + 1$ および $g(x) = x^2$ とします。それから
$$ (g \circ f)(x) = g(2x + 1) = (2x + 1)^2, \qquad (f \circ g)(x) = f(x^2) = 2x^2 + 1 . $$
$x = 1$ では、1 つ目は $9$ を与え、2 つ目は $3$ を与えます。したがって、$g \circ f \neq f \circ g$: 合成は可換ではありません。
:::

場合によっては、2 つの合成のうち 1 つだけが意味をなすことがあります。 $f \colon \mathbb{N} \to \mathbb{R}$、$f(n) = \sqrt{n}$、および $g \colon \mathbb{R} \to \mathbb{R}$、$g(x) = x - 5$ の場合、複合 $g \circ f$ は、$\mathbb{N}$ から $\mathbb{R}$ までの関数です。 $g(1) = -4$ は $f$ のドメイン $\mathbb{N}$ にないため、コンポジット $f \circ g$ は定義されていません。

## 構成は連想的です

3 つの関数を使用すると、2 つの方法で作成できます。どちらも同じ機能を提供します。

::: proposition prop:fun-comp-assoc (構成の結合性)
$f \colon A \to B$、$g \colon B \to C$、$h \colon C \to D$とします。それから
$$ h \circ (g \circ f) = (h \circ g) \circ f . $$
:::

::: proof
両側とも$A$から$D$までの関数です。 @prop:fun-equal-functions では、それらの値を比較するだけで十分です。 $a \in A$ごとに、
$$ (h \circ (g \circ f))(a) = h((g \circ f)(a)) = h(g(f(a))) $$
そして
$$ ((h \circ g) \circ f)(a) = (h \circ g)(f(a)) = h(g(f(a))) . $$
値が一致するため、関数は同等になります。
:::

::: lean prop:fun-comp-assoc
:::

したがって、括弧なしで $h \circ g \circ f$ と書くことができます。つまり、$f$、次に $g$、次に $h$ を適用します。長いチェーンにも同じことが当てはまります。

## 恒等関数

各セットの 1 つの関数は何も行いません。

::: definition def:fun-identity (恒等関数)
集合 $A$ の **恒等関数** は、各 $a \in A$ に対する $\operatorname{id}_A(a) = a$ を持つ関数 $\operatorname{id}_A \colon A \to A$ です。
:::

恒等関数で合成しても何も変わりません。 $f \colon A \to B$の場合、
$$ f \circ \operatorname{id}_A = f \qquad\text{and}\qquad \operatorname{id}_B \circ f = f , $$
なぜなら、双方が $a \in A$ ごとに $f(a)$ を与えるからです。恒等関数は、乗算において数値 1 の役割を果たします。 @sec:inverse-functions では、関数を元に戻すことが何を意味するかを説明するのに役立ちます。

## コンポジットとプリイメージ

合成の下のプリイメージは、逆の順序で取得された 2 つのプリイメージから取得されます。 $T \subseteq C$ の場合、
$$ (g \circ f)^{-1}(T) = f^{-1}(g^{-1}(T)) . $$
それを確認するには、$a \in A$ を取得してください。次に、$g(f(a)) \in T$ のとき、つまり $f(a) \in g^{-1}(T)$ のとき、つまり $a$ が右側にあるとき、$a$ は左側にあります。後ろ向きに歩くため、順序が逆になります。まず $g$ に沿って戻り、次に $f$ に沿って戻ります。

::: example ex:fun-composite-machine (数式をステップに分割する)
$\mathbb{R}$ 上の関数 $F(x) = \sqrt{x^2 + 1}$ は複合です。 $f(x) = x^2$、$g(y) = y + 1$、$h(z) = \sqrt{z}$を$[0, \infty)$にしましょう。次に、$F = h \circ g \circ f$。$f$ は $\mathbb{R}$ から $[0, \infty)$ に、$g$ は $[0, \infty)$ から $[0, \infty)$ になります。微積分の連鎖則は、ステップの導関数からそのような複合材料の導関数を計算します。
:::

::: check chk:fun-composition
1. @fig:composition-chain の機能については、$(g \circ f)(2)$ および $(g \circ f)(3)$ を検索してください。 $g \circ f$ が $y$ にマップされる $A$ の要素はありますか?
2. Let $f(x) = x + 3$ and $g(x) = 2x$ on $\mathbb{R}$. Find $g \circ f$, $f \circ g$ and $f \circ f$.
3. Find functions $f$ and $g$ from $\mathbb{R}$ to $\mathbb{R}$, neither of them the identity, with $g \circ f = f \circ g$.
:::
