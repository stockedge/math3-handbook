---
title: 超有限再帰定理
---

第 2 章の再帰定理は、開始値からの $\omega$ 上の関数と次の値の規則を定義します。順序数についてはさらに詳しく説明します。$\alpha$ の値は、$\alpha$ より下のすべての値に依存する可能性があります。値は任意のセットである場合もあるため、関数はクラスであり、最初にこれを正確にします。

## クラス関数

::: definition def:tfr-class-function (クラス関数)
*クラス関数* $F$ は、各 $x$ に対して $\psi(x, y)$ を含む $y$ が最大 1 つ存在するように、式 $\psi(x, y)$ で指定され、場合によってはパラメーターが指定されます。 $F$ の *ドメイン* は、そのような $y$ が存在する $x$ のクラスであり、$F(x)$ はこの $y$ です。 $F$ は、ドメインが $D$ の場合、クラス $D$ のクラス関数であると言います。
:::

::: lean def:tfr-class-function
:::

第 1 章では、置換公理 (@def:zfc-replacement) のクラス関数を使用しました。$F$ の領域内の集合 $A$ の場合、イメージ $F[A] = \{F(x) : x \in A\}$ は集合です。同じ公理により、制約 $F \restriction A = \{(x, F(x)) : x \in A\}$ が得られます。これは、@def:zrel-function の意味での集合および関数です。すべてのセットの $x \mapsto \{x\}$ などのクラス関数は、そのドメインがセットではないため、セットではありません。

順序数上のクラス関数 $F$ および順序数 $\alpha$ の場合、集合 $F \restriction \alpha$ は、$\alpha$ の下の $F$ の値をリストする関数です。再帰定理によれば、このリストに適用されるルールとして $F(\alpha)$ を与えることができます。

## 定理

::: theorem thm:tfr-recursion (超有限再帰)
$G$ をすべてのセットのクラス関数とします。順序数には次のようなクラス関数 $F$ があります。
$$ F(\alpha) = G(F \restriction \alpha) \quad \text{for each ordinal } \alpha . $$ {#eq:tfr-再帰}
:::

定理が与える原理は **超有限再帰** です。たとえば、$g$ が関数の場合は $G(g)$ 、それ以外の場合は $\emptyset$ の範囲を $G(g)$ とします。次に、$F(\alpha) = \{F(\beta) : \beta < \alpha\}$、そして $\alpha$ ごとに @thm:tfr-induction $F(\alpha) = \alpha$ となります。

::: proof
関数 $g$ の定義域が各 $\beta < \alpha$ の順序数 $\alpha$ および $g(\beta) = G(g \restriction \beta)$ である場合、関数 $g$ を *$\alpha$ 近似* と呼びます。 $\alpha$の下の$F$の作品です。私たちは 3 つの主張を証明します。

*主張 1: 2 つの近似は、両方が定義されている場合には一致します。* $g$ を $\alpha$ 近似とし、$h$ を $\gamma$ 近似とし、$\alpha \le \gamma$ とします。整然とした $\alpha$ 上の @thm:tfr-induction による $\beta < \alpha$ に対する $g(\beta) = h(\beta)$ を表示します。 $g$ と $h$ が $\beta$ の下で一致する場合は、$g \restriction \beta = h \restriction \beta$、つまり $g(\beta) = G(g \restriction \beta) = G(h \restriction \beta) = h(\beta)$ になります。特に、各 $\alpha$ に対して、最大 1 つの $\alpha$ 近似が存在します。

*主張 2: 各順序数 $\alpha$ に対して、$\alpha$ 近似が存在します。* @thm:tfr-induction のパート 2 を使用します。各 $\beta < \alpha$ に対して、請求項 1 によって一意の $\beta$ 近似 $g_\beta$ があるとします。ルール $\beta \mapsto g_\beta$ は、集合 $\alpha$ 上のクラス関数であるため、置換により、
$$ g = \{(\beta, G(g_\beta)) : \beta < \alpha\} $$
は集合であり、ドメイン $\alpha$ を持つ関数です。 $\gamma < \beta < \alpha$にしましょう。次に、$g_\beta \restriction \gamma$ は $\gamma$ 近似であるため、$g_\gamma$、および $g_\beta(\gamma) = G(g_\beta \restriction \gamma) = G(g_\gamma) = g(\gamma)$ になります。つまり、$g \restriction \beta = g_\beta$、および$g(\beta) = G(g_\beta) = G(g \restriction \beta)$です。したがって、$g$ は $\alpha$ 近似になります。

*主張 3: $F$ の定義。* $\psi(\alpha, y)$ が次のように言うとします: $\alpha$ は順序数であり、$y = G(g)$ との $\alpha$ 近似 $g$ があります。請求項 1 および 2 により、これは、順序数上のクラス関数 $F$ を $F(\alpha) = G(g_\alpha)$ で定義します。 $\beta < \alpha$ の場合、関数 $g_\alpha \restriction \beta$ は $g_\beta$ であるため、$g_\alpha(\beta) = G(g_\beta) = F(\beta)$ になります。したがって、$F \restriction \alpha = g_\alpha$、および $F(\alpha) = G(F \restriction \alpha)$ となります。
:::

::: lean thm:tfr-recursion
:::

@fig:tfr-approximations は近似値を示します。それぞれは順序数の関数であり、長い関数は短い関数に続きます。したがって、それらの結合はすべての順序数に対する関数であり、この結合は $F$ です。しかし、集合のクラスの和集合は一般にクラスであって集合ではなく、証明はそれを集合として形成しません。式 $\psi$ により $F$ が得られます。

::: figure fig:tfr-approximations {fig=f3-tfr-approximations width=0.9}
超有限再帰によって定義された関数 $F$ への近似 $g_3$、$g_\omega$、および $g_{\omega + 2}$。近似 $g_\alpha$ は、各 $\beta < \alpha$ に値を持ちます。薄い垂直線は、同じ $\beta$ で値を結合します。2 つの近似は、両方に値がある場合に一致するため、各行はその上の行に続きます。色の付いた関数 $F$ は、それらの和集合です。
:::

## 代替品が登場する場所

請求項 2 は、$\beta < \alpha$ の近似 $g_\beta$ から集合 $g$ を形成します。後継の $\alpha = \delta + 1$ の場合は、代わりに $g_\delta$ に 1 ペアを追加できます。ただし、極限 $\lambda$ では、$g_\lambda$ は無限に多くの近似の和集合であり、1908 年の Zermelo システムの公理は、一般に、ある集合にそれらすべてが含まれることを証明しません。置換により集合 $\{g_\beta : \beta < \lambda\}$ が得られます。これは定理に欠かせないステップです。第 1 章では、置換が必要なセット (@ex:zfc-replacement-tower) を示しましたが、その証明はこの種の再帰です。

## 独自性

::: proposition prop:tfr-recursion-unique (解決策はユニークです)
$F$ と $F'$ を順序数上のクラス関数とし、各順序数 $\alpha$ に対して $F(\alpha) = G(F \restriction \alpha)$ と $F'(\alpha) = G(F' \restriction \alpha)$ を使用します。次に、$\alpha$ ごとに $F(\alpha) = F'(\alpha)$ になります。
:::

::: proof
@thm:tfr-induction のパート 2 による。それぞれの $\beta < \alpha$ が $F(\beta) = F'(\beta)$ の場合、$F \restriction \alpha = F' \restriction \alpha$、つまり $F(\alpha) = G(F \restriction \alpha) = G(F' \restriction \alpha) = F'(\alpha)$ になります。
:::

::: lean prop:tfr-recursion-unique
:::

## 十分に根拠のある関係に基づいた再帰

同じ証明は、集合 $A$ 上の十分に根拠のある関係 $R$ に対しても機能します。値 $F(x)$ は、$x$ および $x$ の前の値に依存する可能性があります。制限 $F \restriction \operatorname{pred}_R(x)$ は $F \restriction \alpha$ の代わりに使用され、@prop:tfr-well-founded-induction は @thm:tfr-induction の代わりに使用されます。

::: theorem thm:tfr-recursion-wf (十分に根拠のある関係に基づいた再帰)
$R$ を集合 $A$ 上の十分に根拠のある関係とし、$G$ を集合のすべてのペア上の 2 つの変数のクラス関数とします。次のようなドメイン $A$ を持つ関数 $F$ が 1 つだけあります。
$$ F(x) = G(x, F \restriction \operatorname{pred}_R(x)) \quad \text{for each } x \in A . $$
:::

::: lean thm:tfr-recursion-wf
:::

@sec:tfr-well-founded のランクは例です。$G(x, g)$ は、$g$ に 1 を加えた最大値、または $g$ が空の場合は $0$ です。ここで、$F$ は、そのドメインがセット $A$ であるため、セットです。 @exr:tfr-recursion-proof では、$R$ の下で下向きに閉じられた $A$ のサブセットで定義された近似を使用して証明を作成します。

::: check chk:tfr-recursion
1. 関数 $g$ を $G(g) = \bigcup \operatorname{ran} g$ とし、他のセット $x$ を $G(x) = \emptyset$ とします。 @thm:tfr-recursionの関数$F$とは何ですか？
2. 関数 $g$ を $G(g) = \{\operatorname{ran} g\}$ とします。 $F(0)$、$F(1)$、および $F(2)$ を計算します。
3. 証明の請求項 2 で、集合 $g$ を与える公理はどれですか?なぜ証明ではすべての近似を結合することができないのでしょうか?
:::
