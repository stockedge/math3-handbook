---
title: 理論と一貫性
---

数学では公理から導き出します。 @sec:fnd-practice の群の公理、第 5 章の順序の公理、および第 10 章の算術の公理は文です。それらからの証明は、その開いた仮定が公理である導出です。

::: definition def:fnd-consistent-theory (理論、一貫した理論)
$\mathcal{L}$ を一次言語とする。 $\mathcal{L}$ の *理論* は、$\mathcal{L}$ の文の集合 $T$ であり、その要素は $T$ の *公理 * です。文 $\sigma$ は、$T \vdash \sigma$ のときの $T$ の *定理* です。 **一貫した理論** は、$T$ と $T \nvdash \bot$ の理論です。
:::

::: lean def:fnd-consistent-theory
:::

理論は無限である可能性がありますが、導出では有限の多くの公理が使用されるため、$T \vdash \varphi$ は、@prop:pnd-finite-assumptions のように、有限の $T_0 \subseteq T$ に対する $T_0 \vdash \varphi$ のときに正確に当てはまります。 @prop:psc-consistent-iff の事実は、同じ証明を持つ理論に当てはまります。これらの証明は第 3 章のルールのみを使用するためです。 したがって、$T$ は、各式を導出するときに正確に矛盾し、$T \nvdash \sigma$ は、$T \cup \{\neg \sigma\}$ が矛盾しないときに正確に、そして $T$ は、$T$ の各有限サブセットが矛盾しないときに正確に矛盾します。

公理は文であるため、公理が ${\forall}\mathrm{I}$ のステップをブロックすることはありません。これにより、$x \cdot e = x$ などの自由変数を含む定理を、すべての $x$ に関するステートメントとして通常の解釈が得られます。

::: proposition prop:fnd-closure (定理の自由変数)
$T$ を理論、$\varphi$ を式、$x$ を変数とします。次に、$T \vdash \forall x \, \varphi$ の場合に限り、$T \vdash \varphi$ になります。
:::

::: proof
$D$ の導出により $T \vdash \varphi$ の場合、$D$ の開いた仮定は公理であり、その中で $x$ は自由ではないため、${\forall}\mathrm{I}$ は $\forall x \, \varphi$ を与えます。逆に、$x$ という用語を含む ${\forall}\mathrm{E}$ は、$\forall x \, \varphi$ から $\varphi$ を与えます。
:::

::: lean prop:fnd-closure
:::

## モデルは一貫性を与える

理論が矛盾していることを示すために、$\bot$ の導出を 1 つ挙げます。一貫性があることを示すには、すべての派生を除外する必要があり、健全性はこれを 1 つの構造に還元します。

::: corollary cor:fnd-consistent-if-model (モデルのある理論は一貫している)
理論 $T$ にモデルがある場合、$T$ は一貫しています。
:::

::: proof
$\mathfrak{A} \models T$ にしましょう。 $T \vdash \bot$ の場合、$T \models \bot$ × @thm:fnd-soundness、つまり $\mathfrak{A} \models \bot$ ですが、これは false です。
:::

::: lean cor:fnd-consistent-if-model
:::

@sec:fnd-practice の公理 G1、G2、G3 は一貫した理論を形成します。加算を伴う整数と $e$ の定数 $0$ がモデルです。同じ方法で、文が理論から独立していることを示します。文 $\forall x \, \forall y \, (x \cdot y = y \cdot x)$ は G1、G2、G3 の定理ではありません。 $\cdot$ の合成と $e$ の単位マップを備えた $\{1, 2, 3\}$ の 6 つの順列は公理のモデルであり、そのうちの 2 つは可換ではありません。整数はそれが破綻するモデルであるため、その否定も定理ではありません。ある文 $\sigma$ に対して $\sigma$ も $\neg \sigma$ も導き出さない理論は *不完全* と呼ばれ、この意味で群の理論は不完全です。

第 7 章のゲーデルの完全性定理は、@cor:fnd-consistent-if-model の逆を与えます。つまり、それぞれの一貫した理論にはモデルがあります。第 11 章では、この方法の限界を示します。算術の公理の場合、一貫性の証明には公理そのもの以外のものも使用する必要があります。

## 演繹定理

数学では、新しい仮定として $\sigma$ を追加することで、公理から「$\sigma$ であれば $\varphi$」を証明します。ルール ${\to}\mathrm{I}$ により、これが定理となります。

::: theorem thm:fnd-deduction (演繹定理)
$T$ を理論、$\sigma$ を文、$\varphi$ を式とします。次に、$T \vdash \sigma \to \varphi$ の場合に限り、$T \cup \{\sigma\} \vdash \varphi$ になります。
:::

::: proof
これは、@sec:fnd-equality が引き継いだ 1 次微分用の @prop:pnd-move-assumption です。 $T \cup \{\sigma\}$ のオープン仮定を使用した $\varphi$ の導出から、葉 $\sigma$ を排出する ${\to}\mathrm{I}$ のステップは $\sigma \to \varphi$ を与え、${\to}\mathrm{I}$ には条件がありません。逆に、$\sigma$ を仮定した ${\to}\mathrm{E}$ は、$\sigma \to \varphi$ から $\varphi$ を与えます。
:::

::: lean thm:fnd-deduction
:::

この計算では、証明は文だけでなく、各式 $\sigma$ に対しても機能します。自由変数 $x$ を使用した仮定は、固有変数条件がその下の $x$ で ${\forall}\mathrm{I}$ を停止するため、$x$ の 1 つの値に関するステートメントのままになります。一部のテキストでは、@def:fol-model の後の発言のように、全閉包として自由変数をもつ公理を読み取り、すべての場合において $\varphi$ から $\forall x \, \varphi$ を導出させます。 @exr:fnd-hilbert の一般化規則を備えたヒルベルト システムはこの種のものです。次に、$P(x)$ は $\forall x \, P(x)$ を「導き出します」が、$P(x) \to \forall x \, P(x)$ は無効であり、演繹定理は仮定 $P(x)$ (@exr:fnd-deduction-free) に対して失敗します。文を公理として使用すると、両方の読み方が一致するため、理論が文のセットとなるのです。

::: check chk:fnd-theories
1. $\{\forall x \, P(x), \exists x \, \neg P(x)\}$ 理論が $\bot$ の導出によって矛盾していることを示します。
2. $\{\exists x \, \exists y \, \neg (x = y)\}$ 理論は一貫していますか? $\forall x \, \forall y \, (x = y)$を導き出すのでしょうか？
3. @thm:fnd-deduction と RAA を使用して、$T \cup \{\neg \sigma\}$ が矛盾している場合に限り、文 $\sigma$ ごとに $T \vdash \sigma$ であることを示します。
:::
