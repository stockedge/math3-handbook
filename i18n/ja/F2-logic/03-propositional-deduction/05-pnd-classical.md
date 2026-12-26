---
title: 古典的推論
---

@sec:pnd-and-implies および @sec:pnd-or-negation の規則は、それぞれのトートロジーを導出しません。後述するように、それらは $\neg \neg (p \vee \neg p)$ を与えますが、$p \vee \neg p$ は与えません。欠けているルールは、F1 の [[矛盾による証明|矛盾による証明]] です。$A$ を証明するには、「$A$ ではない」と仮定して矛盾を導き出します。

## ルール RAA

ルール **reductio ad absurdum**、略して RAA は、仮定 $\neg \varphi$ からの $\bot$ の導出から $\varphi$ を導出し、その仮定を解消します。
$$ \dfrac{\begin{matrix} [\neg \varphi]^{n} \\ \vdots \\ \bot \end{matrix}}{\varphi}\ \mathrm{RAA}^{n} $$
同じ前提に適用される ${\to}\mathrm{I}$ と比較してください。このルールでは $\neg \varphi \to \bot$ が得られ、これは $\neg \neg \varphi$ になります。 RAA は $\neg \neg \varphi$ から $\varphi$ へとさらに一歩進みます。ルール ${\bot}\mathrm{E}$ は、何も排出しない RAA の場合です。 @fig:pnd-rule-chart は $\bot$ の行に RAA を置きますが、これは接続詞の導入規則ではありません。

::: proposition prop:pnd-excluded-middle (除外された中間)
各式 $\varphi$、$\vdash \varphi \vee \neg \varphi$。
:::

::: proof
$[\neg (\varphi \vee \neg \varphi)]^1$ と仮定します。 $[\varphi]^2$ から ${\vee}\mathrm{I}$ によって $\varphi \vee \neg \varphi$ を取得し、仮定 1 により ${\to}\mathrm{E}$ によって $\bot$ を取得します。つまり、${\to}\mathrm{I}^2$による$\neg \varphi$、および${\vee}\mathrm{I}$による$\varphi \vee \neg \varphi$です。再び仮定 1 を使用すると、$\bot$ が得られ、$\mathrm{RAA}^1$ は $\varphi \vee \neg \varphi$ になります。 @fig:pnd-raa の左側のツリーは、$\varphi = p$ の派生です。
:::

::: lean prop:pnd-excluded-middle
:::

::: figure fig:pnd-raa {fig=f2-pnd-raa width=0.95}
同じ上部を持つ 2 つのツリー。これは、仮定 $\neg (p \vee \neg p)$ から $\bot$ を導き出します。左: RAA は $p \vee \neg p$ でツリーを終了します。右: ${\to}\mathrm{I}$ は $\neg \neg (p \vee \neg p)$ で終了します。右側のツリーは RAA を使用していません。
:::

::: proposition prop:pnd-double-negation (二重否定)
各式 $\varphi$、$\vdash \neg \neg \varphi \to \varphi$。
:::

::: proof
$$ \dfrac{\dfrac{\dfrac{[\neg \neg \varphi]^1 \quad [\neg \varphi]^2}{\bot}\ {\to}\mathrm{E}}{\varphi}\ \mathrm{RAA}^2}{\neg \neg \varphi \to \varphi}\ {\to}\mathrm{I}^1 $$
:::

::: lean prop:pnd-double-negation
:::

::: proposition prop:pnd-peirce (パースの法則)
すべての式 $\varphi$ および $\psi$、$\vdash ((\varphi \to \psi) \to \varphi) \to \varphi$。
:::

::: proof
$[(\varphi \to \psi) \to \varphi]^1$ および $[\neg \varphi]^2$ と仮定します。 $[\varphi]^3$ と $[\neg \varphi]^2$ から $\bot$ が得られ、次に ${\bot}\mathrm{E}$ によって $\psi$ が得られ、次に ${\to}\mathrm{I}^3$ によって $\varphi \to \psi$ が得られます。仮定 1 では、${\to}\mathrm{E}$ は $\varphi$ を与え、仮定 2 では、$\bot$ を与えます。次に、$\mathrm{RAA}^2$ は $\varphi$ を与え、${\to}\mathrm{I}^1$ は次の式を与えます。
$$ \dfrac{\dfrac{\dfrac{[\neg \varphi]^2 \quad \dfrac{[(\varphi \to \psi) \to \varphi]^1 \quad \dfrac{\dfrac{\dfrac{[\neg \varphi]^2 \quad [\varphi]^3}{\bot}\ {\to}\mathrm{E}}{\psi}\ {\bot}\mathrm{E}}{\varphi \to \psi}\ {\to}\mathrm{I}^3}{\varphi}\ {\to}\mathrm{E}}{\bot}\ {\to}\mathrm{E}}{\varphi}\ \mathrm{RAA}^2}{((\varphi \to \psi) \to \varphi) \to \varphi}\ {\to}\mathrm{I}^1 $$
:::

::: lean prop:pnd-peirce
:::

パースの法則には結合語 $\to$ しかありませんが、導出には $\bot$ と RAA が必要です。第 4 章では、その派生ごとに RAA が使用されていることを示します。

## 直観主義的な論理

::: definition def:pnd-intuitionistic (直観的な導出)
ルール RAA を使用しない導出は直観的です。オープン仮定の公式が $\Gamma$ である $\varphi$ の直観的導出がある場合、$\Gamma \vdash_{\mathrm{i}} \varphi$ と書きます。 RAA 以外の 9 つのルールの体系は **直観論理**、RAA を含む体系は古典論理です。
:::

::: lean def:pnd-intuitionistic
:::

直観的な導出はそれぞれ導出であるため、$\Gamma \vdash_{\mathrm{i}} \varphi$ は $\Gamma \vdash \varphi$ を意味します。 @sec:pnd-and-implies と @sec:pnd-or-negation の導出は直観的であり、@fig:pnd-raa の正しいツリーである $\vdash_{\mathrm{i}} \neg \neg (p \vee \neg p)$ も同様です。逆は失敗します: $\nvdash_{\mathrm{i}} p \vee \neg p$ および $\nvdash_{\mathrm{i}} \neg \neg p \to p$。これらはすべての直観主義的導出に関する事実であり、第 4 章では、2 つの真理値の代わりに 3 つの真理値の表を使用してそれらを証明します。

なぜRAAを放棄する人がいるでしょうか？派生を構造として読みます。オープンな仮定を持たない $\varphi \vee \psi$ の直観的な導出は、$\varphi$ または $\psi$ のいずれかの導出に変えることができ、それがどちらであるかを示します。第 6 章のロジックの $\exists x\, P(x)$ を導出すると、同様に $P(x)$ を使用した $x$ が得られます。 RAAはこれを打破します。 @fig:pnd-raa における $p \vee \neg p$ の導出では、どちらの側が成り立つかはわかりません。 $\neg (p \vee \neg p)$ が $\bot$ につながることだけを示しています。数学では、ある物体が存在することを矛盾によって証明しても、それを見つける方法が得られない場合があります。

Lean (F4) ではその違いが重要です。Lean自身のロジックは、公理 `Classical.choice` を除いて、直観主義的です。定理 `Classical.em : p ∨ ¬p` はその公理を使用しており、Leanはそれに依存する各定理をマークします。 @sec:pnd-lean は、この章のルールをLean用語として示します。Leanの定理 `Classical.not_not` は、$\neg \neg p$ と $p$ が同等であり、@prop:pnd-double-negation に相当することを示しています。しかし、この 2 つは異なる記述です。Leanの定理はLeanの命題に関するものであり、この章の記述は公式の導出に関するものです。

::: check chk:pnd-classical
1. RAA を使用せずに $\vdash \neg \neg \neg \varphi \to \neg \varphi$ を導出します。
2. $\neg \varphi \to \psi \vdash \neg \psi \to \varphi$を導き出します。 RAA が必要なステップはどれですか?
3. 派生では ${\bot}\mathrm{E}$ を使用しますが、RAA は使用しません。直感的ですか？
:::
