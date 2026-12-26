---
title: 選言、ファルサム、否定
---

## 論理和

「$A$ または $B$」を証明するには、2 つのうちの 1 つを証明すれば十分です。目標 $C$ に「$A$ または $B$」を使用するには、$C$ を 2 回証明します。1 回目は $A$ という仮定のもとで、もう 1 回目は仮定 $B$ のもとで証明します。これは F1 の [[事例別証明|事例別証明]] です。ルール ${\vee}\mathrm{E}$ には、論理和、最初のケースからの $\chi$ の導出、および 2 番目のケースからの $\chi$ の導出という 3 つの前提があります。 2ケースに2枚のラベルを付けて排出します。
$$ \dfrac{\varphi}{\varphi \vee \psi}\ {\vee}\mathrm{I} \qquad \dfrac{\psi}{\varphi \vee \psi}\ {\vee}\mathrm{I} \qquad \dfrac{\varphi \vee \psi \quad \begin{matrix} [\varphi]^{m} \\ \vdots \\ \chi \end{matrix} \quad \begin{matrix} [\psi]^{n} \\ \vdots \\ \chi \end{matrix}}{\chi}\ {\vee}\mathrm{E}^{m, n} $$
ラベル $m$ は、2 番目の施設でのみ $\varphi$ を排出し、$n$ は 3 番目の施設でのみ $\psi$ を排出します。第一前提の仮定 $\varphi$ は、このステップでは解消されません。

::: example ex:pnd-or-cases (事例による証明)
@fig:pnd-or-elim は、$(p \wedge q) \vee (p \wedge r)$ から $p$ を派生します。いずれの場合も、${\wedge}\mathrm{E}$ は $p$ を与え、${\vee}\mathrm{E}^{1, 2}$ は 2 つのケースを結合します。未解決の仮定は $\{((p \wedge q) \vee (p \wedge r), 0)\}$ です。
:::

::: figure fig:pnd-or-elim {fig=f2-pnd-or-elim width=0.7}
事例による証明。分離は左側にあります。各ケースには独自の仮定とラベルが付いた独自の分岐があり、同じ式 $p$ で終わります。ルール ${\vee}\mathrm{E}^{1, 2}$ は、最初のブランチで $[p \wedge q]^1$ をディスチャージし、2 番目のブランチで $[p \wedge r]^2$ をディスチャージします。
:::

::: example ex:pnd-or-commute (分離通勤)
$$ \dfrac{p \vee q \quad \dfrac{[p]^1}{q \vee p}\ {\vee}\mathrm{I} \quad \dfrac{[q]^2}{q \vee p}\ {\vee}\mathrm{I}}{q \vee p}\ {\vee}\mathrm{E}^{1, 2} $$
つまり、$p \vee q \vdash q \vee p$。 2 番目の ${\vee}\mathrm{I}$ はルールの左側の形式を使用し、最初の ${\vee}\mathrm{I}$ は右側の形式を使用します。
:::

## ファルスム

式 $\bot$ は、それぞれの割り当てにおいて false であり、それを導入するルールはありません。消去法により $\bot$ に到達しますが、ほとんどの場合、$\varphi$ と $\varphi \to \bot$ から ${\to}\mathrm{E}$ になります。 $\bot$ を使用するには、次の式を結論付けることができます。
$$ \dfrac{\bot}{\varphi}\ {\bot}\mathrm{E} $$
この規則は ex false と呼ばれます。矛盾からは、あらゆる結果が得られます。どの代入も前提を真にするものではないので、これは健全です。

## 否定と等価

$\neg \varphi$ を $\varphi \to \bot$ と読みます。そうすれば、否定には新しいルールは必要ありません。 $\neg \varphi$ を証明するには、$\varphi$ を仮定して $\bot$ を導き出します。これは ${\to}\mathrm{I}$ で、一部の書籍では ${\neg}\mathrm{I}$ と呼ばれています。 $\neg \varphi$ と $\varphi$ から、${\to}\mathrm{E}$ によって $\bot$ (${\neg}\mathrm{E}$ とも呼ばれます) が得られます。 $\varphi \to \bot$ と $\neg \varphi$ は各割り当てで同じ値を持つため、読み取り値は表と一致します。同様に、$\varphi \leftrightarrow \psi$ は $(\varphi \to \psi) \wedge (\psi \to \varphi)$ の略なので、そのルールは $\wedge$ および $\to$ のルールになります。

::: example ex:pnd-negation (否定を伴う 3 つの導出)
1. $\vdash \varphi \to \neg \neg \varphi$。 $[\varphi]^1$ および $[\neg \varphi]^2$ と仮定します。 ${\to}\mathrm{E}$ は $\bot$ を与えます。 ${\to}\mathrm{I}^2$ は $\neg \neg \varphi$ を与え、${\to}\mathrm{I}^1$ は式を与えます。
2. $\neg \varphi \vdash \varphi \to \psi$。 $[\varphi]^1$ と $\neg \varphi$ から、${\to}\mathrm{E}$ によって $\bot$ を取得し、次に ${\bot}\mathrm{E}$ によって $\psi$ を取得し、次に ${\to}\mathrm{I}^1$ によって $\varphi \to \psi$ を取得します。
3. $\vdash \neg (\varphi \wedge \neg \varphi)$。 $[\varphi \wedge \neg \varphi]^1$ から ${\wedge}\mathrm{E}$ で $\varphi$ と $\neg \varphi$ を取得し、次に ${\to}\mathrm{E}$ で $\bot$ を取得し、その後 ${\to}\mathrm{I}^1$ で式を取得します。
:::

@fig:pnd-opening の導出は、この種の否定を伴う導出です。$p \to q$ と $\neg q$ から、$p$ と ${\to}\mathrm{E}$ の 2 ステップを仮定して、$\neg p$ を導出します。これは、一方向の F1 (@prop:contrapositive) の対偶です。

::: example ex:pnd-de-morgan-or (ド・モルガンの法則)
$\neg (\varphi \vee \psi) \vdash \neg \varphi \wedge \neg \psi$。 $\neg \varphi$ の場合: $[\varphi]^1$ から ${\vee}\mathrm{I}$ によって $\varphi \vee \psi$ を取得し、次に ${\to}\mathrm{E}$ によって $\bot$ と $\neg (\varphi \vee \psi)$ を取得し、次に ${\to}\mathrm{I}^1$ によって $\neg \varphi$ を取得します。同様に、$\neg \psi$ を取得し、${\wedge}\mathrm{I}$ を結合します。
$$ \dfrac{\dfrac{\dfrac{\neg (\varphi \vee \psi) \quad \dfrac{[\varphi]^1}{\varphi \vee \psi}\ {\vee}\mathrm{I}}{\bot}\ {\to}\mathrm{E}}{\neg \varphi}\ {\to}\mathrm{I}^1 \qquad \dfrac{\dfrac{\neg (\varphi \vee \psi) \quad \dfrac{[\psi]^2}{\varphi \vee \psi}\ {\vee}\mathrm{I}}{\bot}\ {\to}\mathrm{E}}{\neg \psi}\ {\to}\mathrm{I}^2}{\neg \varphi \wedge \neg \psi}\ {\wedge}\mathrm{I} $$
ド・モルガンの他の 3 つの法則は @prop:pnd-de-morgan にあります。そのうちの 1 つは @sec:pnd-classical のルールが必要です。
:::

::: check chk:pnd-or-negation
1. $p \vdash \neg \neg (p \vee q)$を導き出します。
2. $\varphi \vee \psi, \neg \varphi \vdash \psi$を導き出します。 $\varphi$ のケースを処理するルールはどれですか?
3. ${\vee}\mathrm{E}^{1, 1}$ では、どちらの場合もラベル 1 が使用されます。これは @def:pnd-derivation で許可されていますか?
:::
