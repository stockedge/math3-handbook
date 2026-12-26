---
title: 存在量指定子の規則
---

「$P(x)$ を持つ $x$ が存在する」ことを証明するために、F1 はオブジェクトを与え、それがプロパティを持っていることを示します。このようなステートメントを使用するには、F1 は「$c$ を $P(c)$ の要素とする」と言い、$c$ について理由を説明し、$c$ には言及しない結論を導き出します。ルール ${\exists}\mathrm{I}$ が先手、${\exists}\mathrm{E}$ が後手です。

::: definition def:fnd-exists-rules (存在量指定子の規則)
$\varphi$ と $\psi$ を式、$x$ を変数、$t$ を項とします。

1. ルール ${\exists}\mathrm{I}$ は、$\varphi$ の $x$ の代わりに使用できる各用語 $t$ について、$\varphi[t/x]$ から $\exists x \, \varphi$ を推論します。
2. ルール ${\exists}\mathrm{E}$ には、$\exists x \, \varphi$ と $\psi$ という 2 つの前提と、結論 $\psi$ があります。 2 番目の前提の導出において、未解決の前提 $\varphi$ をラベル $n$ で解放します。その固有変数は $x$ であり、その固有変数条件は、$x$ が $\psi$ で自由ではなく、$\psi$ の導出に関する他のオープンな仮定でも自由ではないことを示しています。

$$ \dfrac{\varphi[t/x]}{\exists x \, \varphi}\ {\exists}\mathrm{I} \qquad \dfrac{\exists x \, \varphi \quad \begin{matrix} [\varphi]^{n} \\ \vdots \\ \psi \end{matrix}}{\psi}\ {\exists}\mathrm{E}^{n} $$
:::

::: lean def:fnd-exists-rules
:::

ルール ${\exists}\mathrm{I}$ は、ルールとして読み取られる @cor:fol-instance の 2 番目の部分です。 The term $t$ is the witness. ${\exists}\mathrm{E}$ では、固有変数 $x$ が F1 の名前 $c$ の役割を果たします。仮定 $\varphi$ は $x$ が証人であることを示し、条件は名前が新しいことを示します。他の未解決の仮定は $x$ について述べておらず、結論 $\psi$ はそれに言及していません。最初の前提 $\exists x \, \varphi$ は大前提であり、その導出には $x$ が自由であるという未解決の前提が含まれる可能性があります。 the condition does not look at them.

@fig:fnd-exists-elim は、2 番目の前提の導出を囲むボックスでルールを描画します。ボックス内では、$x$ が証人であり、$\varphi$ を何度でも使用できます。特別なことを言えば、$x$ の選択に依存するものは何もありません。これは、@sec:pnd-checking の行のレイアウトのボックスで、その上部に固有変数が書かれています。

::: figure fig:fnd-exists-elim {fig=f2-fnd-exists-elim width=0.95}
The rule ${\exists}\mathrm{E}$ as "let $x$ be a witness".上: @ex:fnd-exists-and の導出。2 番目の前提の導出をボックスで囲みます。固有変数 $x$ は、$[P(x) \wedge Q(x)]^1$ という仮定が有効なボックス内でのみ自由になる可能性があります。以下: 同じ証明を行で示します。ボックスは「let $x$ be such that」で開き、6 行目の前で閉じます。
:::

::: example ex:fnd-exists-and (証人は二度使われた)
$\exists x \, (P(x) \wedge Q(x)) \vdash \exists x \, P(x) \wedge \exists x \, Q(x)$:
$$ \dfrac{\exists x \, (P(x) \wedge Q(x)) \qquad \dfrac{\dfrac{\dfrac{[P(x) \wedge Q(x)]^1}{P(x)}\ {\wedge}\mathrm{E}}{\exists x \, P(x)}\ {\exists}\mathrm{I} \quad \dfrac{\dfrac{[P(x) \wedge Q(x)]^1}{Q(x)}\ {\wedge}\mathrm{E}}{\exists x \, Q(x)}\ {\exists}\mathrm{I}}{\exists x \, P(x) \wedge \exists x \, Q(x)}\ {\wedge}\mathrm{I}}{\exists x \, P(x) \wedge \exists x \, Q(x)}\ {\exists}\mathrm{E}^1 $$
Both steps of ${\exists}\mathrm{I}$ use the witness $x$. ${\exists}\mathrm{E}$ の条件は次のとおりです。$x$ は結論でバインドされており、2 つの葉 $P(x) \wedge Q(x)$ はルールが満たす前提です。
:::

逆は失敗します。 $\exists x \, P(x)$ と $\exists x \, Q(x)$ からそれぞれ証人を立てることができますが、2 人の証人は異なる名前でなければなりません。両方の $x$ で ${\exists}\mathrm{E}$ を使用すると、内側のステップの導出に外側のステップの開いた仮定 $P(x)$ が含まれ、その条件は失敗します。ユニバース $\{0, 1\}$、$P = \{0\}$、および $Q = \{1\}$ の構造は、導出が存在できないことを示しています。つまり、$\exists x \, P(x) \wedge \exists x \, Q(x)$ は満たされますが、$\exists x \, (P(x) \wedge Q(x))$ は満たされません。

::: example ex:fnd-exists-faulty (The witness may not escape)
木
$$ \dfrac{\exists x \, P(x) \qquad [P(x)]^1}{P(x)}\ {\exists}\mathrm{E}^1 $$
結論から言えば、$x$ は無料なので、派生ではありません。そうである場合、$x$ はオープン仮定 $\exists x \, P(x)$ では自由ではないため、${\forall}\mathrm{I}$ は $\exists x \, P(x) \vdash \forall x \, P(x)$ を与えます。 $\{0, 1\}$ と $P = \{0\}$ の構造では、これは真の文から偽の文を推測します。
:::

構造の宇宙は空ではなく、規則もこれに一致します。 $\forall x \, P(x)$ から、用語 $x$ を含むルール ${\forall}\mathrm{E}$ は $P(x)$ を与え、用語 $x$ を含む ${\exists}\mathrm{I}$ は $\exists x \, P(x)$ を与えます。したがって、$\forall x \, P(x) \vdash \exists x \, P(x)$ となり、導出では変数 $x$ を要素として使用します。第 5 章で除外されている空の宇宙では、仮定は真であり、結論は偽となります。

::: check chk:fnd-exists
1. $R(c, c) \vdash \exists x \, R(x, c)$ と $R(c, c) \vdash \exists x \, R(x, x)$ を導出します。 ${\exists}\mathrm{I}$ の各ステップの式 $\varphi$ と項 $t$ を与えます。
2. $\exists x \, \forall y \, R(x, y) \vdash \exists x \, R(x, x)$を導出し、${\exists}\mathrm{E}$の状態を確認します。
3. @ex:fnd-exists-and には、2 つの排出された仮定と ${\exists}\mathrm{I}$ のステップの上の式にある $x$ の $z$ を書き込みます。 Is the result a derivation?
:::
