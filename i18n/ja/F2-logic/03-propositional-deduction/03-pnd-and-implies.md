---
title: 接続詞と含意
---

@fig:pnd-rule-chart の各ルールは、F1 の証明が 1 つの形式のステートメントをどのように使用または生成するかを示します。結論に接続詞があり、その部分からその接続詞を使用して式を構築するルールは、そのルールの **導入ルール** です。前提、大前提に接続詞があり、そこから結論を導き出すルールは**消去ルール**です。このセクションでは、$\wedge$ と $\to$ を扱います。

## 接続詞

「$A$と$B$」を証明するには、$A$を証明し、$B$を証明します。 「$A$ および $B$」からは、$A$ を使用する場合もあれば、$B$ を使用する場合もあります。 $\wedge$ の 3 つのルールは次のとおりです。
$$ \dfrac{\varphi \quad \psi}{\varphi \wedge \psi}\ {\wedge}\mathrm{I} \qquad \dfrac{\varphi \wedge \psi}{\varphi}\ {\wedge}\mathrm{E} \qquad \dfrac{\varphi \wedge \psi}{\psi}\ {\wedge}\mathrm{E} $$
それらのどれも仮定を否定するものではありません。

::: example ex:pnd-and-commute (接続通勤)
1 つの仮定 $p \wedge q$ から $q \wedge p$ を導き出します。
$$ \dfrac{\dfrac{p \wedge q}{q}\ {\wedge}\mathrm{E} \qquad \dfrac{p \wedge q}{p}\ {\wedge}\mathrm{E}}{q \wedge p}\ {\wedge}\mathrm{I} $$
仮定 $p \wedge q$ は 2 つの葉として 2 回発生し、両方ともラベル 0 で開いています。したがって、$p \wedge q \vdash q \wedge p$ となります。
:::

## 含意

F1 で「$A$ であれば $B$」を証明するには、$A$ を仮定して $B$ を証明します。その後、$A$ という仮定は無効になります。ルール ${\to}\mathrm{I}$ も同じことを行い、ラベルはどの仮定を削除するかを示します。 「if $A$ then $B$」を使用するには、$A$ を証明し、$B$ を結論付けます。これは、F1 の法則 ([[modus-ponens]])、規則 ${\to}\mathrm{E}$ です。
$$ \dfrac{\begin{matrix} [\varphi]^{n} \\ \vdots \\ \psi \end{matrix}}{\varphi \to \psi}\ {\to}\mathrm{I}^{n} \qquad \dfrac{\varphi \to \psi \quad \varphi}{\psi}\ {\to}\mathrm{E} $$
${\to}\mathrm{I}$ では、ドットは $\psi$ の導出を表し、ルールはラベル $n$ を持つ各未解決の仮定 $\varphi$ を放電します。 ${\to}\mathrm{I}$ の前提には他の未解決の前提がある可能性があり、それらは未解決のままです。

::: example ex:pnd-h1 (最初のヒルベルト公理)
すべての式 $\varphi$ および $\psi$、$\vdash \varphi \to (\psi \to \varphi)$:
$$ \dfrac{\dfrac{[\varphi]^1}{\psi \to \varphi}\ {\to}\mathrm{I}^2}{\varphi \to (\psi \to \varphi)}\ {\to}\mathrm{I}^1 $$
ルール ${\to}\mathrm{I}^2$ は、オープンされていないため、仮定 $\psi$ を無視します。これは、$p$ および $q$ の $\varphi$ および $\psi$ を含む @fig:pnd-discharge の正しいツリーです。これは引数と一致します: $\varphi$ を想定します。この場合、$\varphi$ は $\psi$ というさらなる仮定のもとでも成立します。
:::

::: example ex:pnd-h2 (第二のヒルベルト公理)
すべての式 $\varphi$、$\psi$ および $\chi$、$\vdash (\varphi \to (\psi \to \chi)) \to ((\varphi \to \psi) \to (\varphi \to \chi))$。ラベル 1 を持つ $\varphi \to (\psi \to \chi)$、ラベル 2 を持つ $\varphi \to \psi$、ラベル 3 を持つ $\varphi$ を仮定します。 ${\to}\mathrm{E}$ の 3 つのステップにより、$\chi$ が得られます。
$$ \dfrac{\dfrac{[\varphi \to (\psi \to \chi)]^1 \quad [\varphi]^3}{\psi \to \chi}\ {\to}\mathrm{E} \qquad \dfrac{[\varphi \to \psi]^2 \quad [\varphi]^3}{\psi}\ {\to}\mathrm{E}}{\chi}\ {\to}\mathrm{E} $$
次に、${\to}\mathrm{I}^3$ は $\varphi \to \chi$ を与え、${\to}\mathrm{I}^2$ は $(\varphi \to \psi) \to (\varphi \to \chi)$ を与え、${\to}\mathrm{I}^1$ は式を与えます。同じラベルを持つ 2 つの葉として、$\varphi$ が 2 回使用され、${\to}\mathrm{I}^3$ が両方を放電すると仮定します。 @sec:pnd-checking の @fig:pnd-checker はツリー全体を描画します。
:::

@ex:pnd-h1 と @ex:pnd-h2 の 2 つの公式は、@sec:pnd-hilbert のヒルベルト システムの最初の 2 つの公理です。自然演繹では、それらは公理ではなく、短い導出を伴う導出可能な公式です。

## 接続と含意の組み合わせ

::: example ex:pnd-curry (2 つの前提または 1 つの結合)
すべての $\varphi$、$\psi$、$\chi$、$\varphi \to (\psi \to \chi) \vdash (\varphi \wedge \psi) \to \chi$:
$$ \dfrac{\dfrac{\dfrac{\varphi \to (\psi \to \chi) \quad \dfrac{[\varphi \wedge \psi]^1}{\varphi}\ {\wedge}\mathrm{E}}{\psi \to \chi}\ {\to}\mathrm{E} \qquad \dfrac{[\varphi \wedge \psi]^1}{\psi}\ {\wedge}\mathrm{E}}{\chi}\ {\to}\mathrm{E}}{(\varphi \wedge \psi) \to \chi}\ {\to}\mathrm{I}^1 $$
その逆の $(\varphi \wedge \psi) \to \chi \vdash \varphi \to (\psi \to \chi)$ は @chk:pnd-and-implies です。プログラムでは、あるフォームから別のフォームへのステップをカリー化と呼びます。
:::

そのような導出はどのようにして見つけられるのでしょうか?ボトムアップで作業します。含意 $\alpha \to \beta$ を導出するには、新しいラベルを持つ $\alpha$ を仮定し、$\beta$ を導出します。接続詞を導出するには、両方の部分を導出します。目標がアトムまたは $\bot$ の場合は、仮定を確認し、それらの 1 つに対して消去ルールを使用します。 @ex:pnd-curry では、目標 $(\varphi \wedge \psi) \to \chi$ は暗黙的であるため、$\varphi \wedge \psi$ を想定します。目標 $\chi$ は仮定 $\varphi \to (\psi \to \chi)$ の終わりなので、2 回削除し、2 つの前提 $\varphi$ と $\psi$ は、$\varphi \wedge \psi$ から ${\wedge}\mathrm{E}$ によって得られます。

導入の後にすぐに同じ接続詞を削除するのは回り道です。たとえば、$\varphi$ および $\psi$ の導出に対する ${\wedge}\mathrm{I}$ に続いて、${\wedge}\mathrm{E}$ から $\varphi$ を実行すると、開始した $\varphi$ の導出が返されます。各消去ルールは、導入ルールが入力したものを式から取り除きます。それ以上でもそれ以下でもありません。迂回路のない導出は証明理論 (F13) で研究され、@sec:pnd-hilbert の数列の計算の開始点となります。

::: check chk:pnd-and-implies
1. $(\varphi \wedge \psi) \to \chi \vdash \varphi \to (\psi \to \chi)$を導き出します。
2. $\vdash (\varphi \wedge \psi) \to \varphi$ と $\vdash \varphi \to (\varphi \wedge \varphi)$ を導出します。
3. @fig:pnd-rule-chart のどのルールが消去ルールであり、それぞれの大前提は何ですか?
:::
