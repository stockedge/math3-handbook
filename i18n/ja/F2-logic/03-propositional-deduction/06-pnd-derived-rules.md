---
title: 派生ルール
---

これまでのところ、単一の派生を構築しました。このセクションでは、すべての導出に関する事実を一度に証明します。仮定を追加したり、ある導出を別の導出の仮定の代わりに置いたり、導出されたルールをあたかもシステムのルールであるかのように使用したりする場合があります。このツールは導出に関する帰納法です。

## 導出の帰納法

::: lemma lem:pnd-induction-derivations (導出の帰納法)
$P$ を導出のプロパティとする。 1 つのノードによる各導出に対して $P$ が成り立つとします。また、各ルールについて、その前提の導出 $D_1, \dots, D_k$ に対して $P$ が成立する場合、@def:pnd-derivation のステップ 2 がそれらから構築する導出に対して $P$ が成立するとします。すると、それぞれの導出に対して $P$ が成り立ちます。
:::

::: proof
ノード数に対する強力な誘導による。 1 つのノードを持つ派生 $D$ には $P$ があります。より大きな導出は、より少ないノードの導出 $D_1, \dots, D_k$ からステップ 2 によって構築されます。これは帰納の仮説により $P$ を持ち、したがって $D$ は $P$ になります。
:::

::: lean lem:pnd-induction-derivations
:::

これは、式の帰納法 (@thm:plf-induction-formulas) と同じ原理であり、同じ理由があります。導出は、1 ノード ツリーを含む最小のセットを形成し、ルールに従って閉じられます。最初の用途はラベルへのコメントです。 $D$ を導出とし、$(\varphi, n)$ をそのオープン仮定とします。代わりに、このペアを持つ各リーフに $0$ というラベルを付けます。 $D$ の帰納法により、結果は同じ結論を伴う導出になります。その未解決の仮定は、$(\varphi, n)$ を $(\varphi, 0)$ に置き換えた $D$ の仮定です。ステップ 2 の条件は、ラベルがルールのラベルであるペアのみを調べます。$0$ がそのようなラベルになることはありません。したがって、役に立つ場合は、すべての未解決の仮定に $0$ というラベルが付いていると仮定することができます。

::: proposition prop:pnd-weakening (弱体化)
$\Gamma \vdash \varphi$ と $\Gamma \subseteq \Delta$ の場合は、$\Delta \vdash \varphi$。
:::

::: proof
オープン仮定の式が $\Gamma$ にある $\varphi$ の派生は、式を $\Delta$ に持ちます。
:::

::: lean prop:pnd-weakening
:::

::: proposition prop:pnd-finite-assumptions (有限に多くの仮定)
$\Gamma \vdash \varphi$ の場合、$\Gamma$ の有限サブセット $\Gamma_0$ の場合は $\Gamma_0 \vdash \varphi$。
:::

::: proof
@lem:pnd-induction-derivations までに、各派生には有限の数のリーフがあります。 $\Gamma_0$ を、$\Gamma$ からの $\varphi$ の導出の公開仮定の式のセットとする。
:::

::: lean prop:pnd-finite-assumptions
:::

@prop:pnd-finite-assumptions には、これほど簡単なテーブルはありません。 「$\Gamma \models \varphi$ の場合、有限 $\Gamma_0 \subseteq \Gamma$ に対して $\Gamma_0 \models \varphi$」というステートメントは第 4 章のコンパクト性定理であり、その証明は完全性と @prop:pnd-finite-assumptions によって行われます。

## カット

::: proposition prop:pnd-cut (カット)
$\Gamma \vdash \varphi$ と $\Delta \cup \{\varphi\} \vdash \psi$ の場合は、$\Gamma \cup \Delta \vdash \psi$。
:::

::: proof
$D$ が $\Gamma$ から $\varphi$ を導き出し、すべての未解決の仮定に $0$ というラベルが付けられ、$E$ が $\Delta \cup \{\varphi\}$ から $\psi$ を導き出します。 @fig:pnd-cut のように、$E$ の開いている各リーフを、$D$ のコピーによって式 $\varphi$ に置き換えます。 $E$ の帰納法により、結果 $E'$ が $\psi$ の派生であることを示します。その公開仮定は、葉 $\varphi$ のない $E$ と $D$ の仮定です。 $E$ のリーフはそのままになるか、$D$ になります。 $E$ のステップでは、前提は帰納法の仮説による導出であり、ステップ 2 の条件が成り立ちます。 $D$ のコピーが追加するペアには $0$ というラベルが付いているため、$E$ のルールはそれらを放電せず、条件はそれらを調べません。他のペアは $E$ のペアです。したがって、$E'$ の開いた仮定の式は $\Gamma \cup \Delta$ にあります。
:::

::: lean prop:pnd-cut
:::

::: figure fig:pnd-cut {fig=f2-pnd-cut width=0.95}
カット。 $p$ および $r$ からの $p \wedge r$ の導出のリーフ $p$ は、$p \wedge q$ からの $p$ の導出によって置き換えられます。結果は、$p \wedge q$ と $r$ から $p \wedge r$ を導き出します。
:::

$D$ 内のラベルは問題を引き起こしません。これらは $D$ 内のルールに属し、$D$ のペアが $E$ に到達する前に放電されます。 $D$ のオープン ラベルは、同じラベルを持つ $E$ のルールによってキャッチされる可能性があるため、証明では最初にそれらを $0$ に設定します。 @fig:pnd-cutは小型のケースを示しています。派生 $E'$ は、$D$ と $E$ を合わせた値より大きくなる場合があります。$D$ は、$E$ のリーフ $\varphi$ ごとに 1 回コピーされます。

::: proposition prop:pnd-move-assumption (仮定を動かす)
各セット $\Gamma$ とすべての式 $\varphi$ および $\psi$: $\Gamma \vdash \varphi \to \psi$ の場合のみ $\Gamma \cup \{\varphi\} \vdash \psi$。
:::

::: proof
$D$ が $\Gamma \cup \{\varphi\}$ から $\psi$ を導出するようにします。 $D$ のどこにも出現しないラベル $n \geq 1$ を選択し、開いている各リーフ $\varphi$ にラベル $n$ を付けます。ラベルに関するコメントのように、結果は派生であり、そのルールには $n$ というラベルが含まれていないため、これらのリーフはまだ開いたままです。次に、${\to}\mathrm{I}^n$ はそれらをすべて放電し、$\Gamma$ から $\varphi \to \psi$ を与えます。逆に、$\Gamma$ と新しいリーフ $\varphi$ からの $\varphi \to \psi$ の導出から、ルール ${\to}\mathrm{E}$ は $\Gamma \cup \{\varphi\}$ から $\psi$ を与えます。
:::

::: lean prop:pnd-move-assumption
:::

@prop:pnd-move-assumption は、第 1 章の意味論的推論 (@prop:plf-semantic-deduction) に相当します。繰り返しますが、$\vdash \varphi_1 \to (\varphi_2 \to \dots (\varphi_m \to \psi) \dots)$ の場合に限り、$\varphi_1, \dots, \varphi_m \vdash \psi$ が与えられます。

## 派生ルール

放電しないルール $\dfrac{\varphi_1 \ \dots \ \varphi_k}{\varphi}$ は、各インスタンスの $\varphi_1, \dots, \varphi_k \vdash \varphi$ の場合の派生ルールです。 @prop:pnd-cut を $k$ 回使用すると、派生ルールはシステムのルールであるかのように派生で使用できます。これは派生の短縮形です。以下に 3 つがあり、その背後に @sec:pnd-or-negation と @sec:pnd-classical の派生があります。
$$ \dfrac{\varphi \to \psi \quad \neg \psi}{\neg \varphi}\ \mathrm{MT} \qquad \dfrac{\varphi}{\neg \neg \varphi}\ {\neg\neg}\mathrm{I} \qquad \dfrac{\neg \neg \varphi}{\varphi}\ {\neg\neg}\mathrm{E} $$
最初の modus tollens は、最後の 2 つのステップを除いた @fig:pnd-opening のツリーです。最初の 2 つは直感的なもので、3 つ目は RAA が必要です。

::: proposition prop:pnd-de-morgan (ド・モルガンの法則)
すべての式 $\varphi$ および $\psi$:

1. $\neg (\varphi \vee \psi) \vdash_{\mathrm{i}} \neg \varphi \wedge \neg \psi$ および $\neg \varphi \wedge \neg \psi \vdash_{\mathrm{i}} \neg (\varphi \vee \psi)$;
2. $\neg \varphi \vee \neg \psi \vdash_{\mathrm{i}} \neg (\varphi \wedge \psi)$;
3. $\neg (\varphi \wedge \psi) \vdash \neg \varphi \vee \neg \psi$。
:::

::: proof
1 の最初の部分は @ex:pnd-de-morgan-or です。 2 番目の場合は、$[\varphi \vee \psi]^1$ と仮定します。 $[\varphi]^2$ の場合、$\neg \varphi \wedge \neg \psi$ の仮定から ${\wedge}\mathrm{E}$ は $\neg \varphi$ を与え、${\to}\mathrm{E}$ は $\bot$ を与えます。 $[\psi]^3$の場合も同様です。次に、${\vee}\mathrm{E}^{2, 3}$ は $\bot$ を与え、${\to}\mathrm{I}^1$ は $\neg (\varphi \vee \psi)$ を与えます。

2 については、$[\varphi \wedge \psi]^1$ とします。 $[\neg \varphi]^2$ の場合、${\wedge}\mathrm{E}$ で $\varphi$ を取得し、${\to}\mathrm{E}$ で $\bot$ を取得します。 $[\neg \psi]^3$の場合も同様です。 $\neg \varphi \vee \neg \psi$ 上の ${\vee}\mathrm{E}^{2, 3}$ は $\bot$ を与え、${\to}\mathrm{I}^1$ は $\neg (\varphi \wedge \psi)$ を与えます。

3 の場合、$[\neg (\neg \varphi \vee \neg \psi)]^1$ とします。 $[\neg \varphi]^2$ から ${\vee}\mathrm{I}$ によって $\neg \varphi \vee \neg \psi$ を取得し、次に仮定 1 で $\bot$ を取得し、$\mathrm{RAA}^2$ によって $\varphi$ を取得します。同様に、$[\neg \psi]^3$と$\mathrm{RAA}^3$では、$\psi$を取得します。次に、${\wedge}\mathrm{I}$ は $\varphi \wedge \psi$ を与え、$\neg (\varphi \wedge \psi)$ の場合、ルール ${\to}\mathrm{E}$ は $\bot$ を与えます。最後に、$\mathrm{RAA}^1$ は $\neg \varphi \vee \neg \psi$ になります。
:::

::: lean prop:pnd-de-morgan
:::

パート 3 の導出では RAA が 3 回使用されており、RAA は回避できません: $\neg (p \wedge q) \nvdash_{\mathrm{i}} \neg p \vee \neg q$。第 4 章の 3 つの値の表にはこれが示されておらず、証明には直観的論理 [@vandalen2013] のクリプキ モデルが使用されています。各法則の両側に同じテーブル (@prop:de-morgan-logic) があるため、F1 のテーブルには違いがありません。

::: check chk:pnd-derived-rules
1. リーフ $\varphi \to \psi$ および $\neg \psi$ を使用してルール MT の導出を記述します。
2. @prop:pnd-move-assumption を使用して、$\varphi, \psi \vdash \varphi \wedge \psi$ から $\vdash \varphi \to (\psi \to \varphi \wedge \psi)$ を表示します。
3. 無限の $\Gamma$ に対する $\Gamma \vdash \varphi$ の場合、最大 10 個の式を持つ $\Gamma_0$ に対する $\Gamma_0 \vdash \varphi$ が続きますか?
:::
