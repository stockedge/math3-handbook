---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:pnd-why
1. $2^{30}$ 行、$10^9$ より多い。理由: 接続詞が true の場合、その各部分は true であり、$p_1$ はそのうちの 1 つです。
2. $p \to q$のみ。他の 2 つは、メタ言語での数式に関する主張です。
3. 特性 3 は不合格です。システムは無仮定から $\bot$ を証明し、$\bot$ は $\emptyset$ の結果ではありません。プロパティ 1、2、および 4 は、たとえば「前提条件なしから任意の式を推論する」という 1 つのルールを持つシステムに当てはまります。
:::

::: answer chk:pnd-trees
1. はい、@def:pnd-derivation のステップ 1 によります。 $p$ を含む各 $\Gamma$ の $p \vdash p$ と $\Gamma \vdash p$ が表示されます。
2. $p$ および $q$ を含む各 $\Gamma$ の $\Gamma \vdash p \wedge q$ が表示されます。
3. いいえ。ルール ${\to}\mathrm{I}^1$ は $p$ をディスチャージし、その前提には $(q, 1)$ と $q \neq p$ のオープン ペアがあるため、ステップ 2 の条件は失敗します。
:::

::: answer chk:pnd-and-implies
1. $[\varphi]^1$ および $[\psi]^2$ と仮定します。 ${\wedge}\mathrm{I}$ は $\varphi \wedge \psi$ を与え、${\to}\mathrm{E}$ と $(\varphi \wedge \psi) \to \chi$ は $\chi$ を与えます。次に、${\to}\mathrm{I}^2$ は $\psi \to \chi$ を与え、${\to}\mathrm{I}^1$ は $\varphi \to (\psi \to \chi)$ を与えます。
2. $[\varphi \wedge \psi]^1$ から、${\wedge}\mathrm{E}$ は $\varphi$ を与え、${\to}\mathrm{I}^1$ は最初の式を与えます。 2 つの葉 $[\varphi]^1$ から、${\wedge}\mathrm{I}$ は $\varphi \wedge \varphi$ を与え、${\to}\mathrm{I}^1$ は両方の葉を排出します。
3. ${\wedge}\mathrm{E}$ (両方の形式)、大前提は $\varphi \wedge \psi$; ${\to}\mathrm{E}$。大前提は $\varphi \to \psi$ (小前提は $\varphi$)。 ${\vee}\mathrm{E}$、大前提は$\varphi \vee \psi$。と${\bot}\mathrm{E}$、大前提は$\bot$です。 RAA は $\bot$ の行にありますが、どちらでもありません。
:::

::: answer chk:pnd-or-negation
1. $[\neg (p \vee q)]^1$ と仮定します。 $p$ から、${\vee}\mathrm{I}$ は $p \vee q$ を与え、${\to}\mathrm{E}$ は $\bot$ を与えます。次に、${\to}\mathrm{I}^1$ は $\neg \neg (p \vee q)$ を与えます。
2. $\varphi \vee \psi$ で ${\vee}\mathrm{E}^{1, 2}$ を使用します。 $[\varphi]^1$ の場合、${\to}\mathrm{E}$ と $\neg \varphi$ は $\bot$ を与え、${\bot}\mathrm{E}$ は $\psi$ を与えます。ケース $[\psi]^2$ はリーフ $\psi$ です。ルール ${\bot}\mathrm{E}$ は、$\varphi$ のケースを処理します。
3. はい。ステップ 2 の条件は、各前提で独自にチェックされます。ラベル 1 は、最初のケースでは $\varphi$ を排出し、2 番目のケースでは $\psi$ を排出します。
:::

::: answer chk:pnd-classical
1. $[\neg \neg \neg \varphi]^1$ および $[\varphi]^2$ と仮定します。 $[\neg \varphi]^3$ と $\varphi$ からは $\bot$ が得られ、${\to}\mathrm{I}^3$ からは $\neg \neg \varphi$ が得られます。 $\neg \neg \neg \varphi$ の場合、${\to}\mathrm{E}$ は $\bot$ になります。次に、${\to}\mathrm{I}^2$ は $\neg \varphi$、${\to}\mathrm{I}^1$ に式を与えます。
2. $[\neg \psi]^1$ および $[\neg \varphi]^2$ と仮定します。 ${\to}\mathrm{E}$ と $\neg \varphi \to \psi$ を組み合わせると $\psi$ が得られ、$\neg \psi$ を組み合わせると $\bot$ が得られます。 $\mathrm{RAA}^2$ は $\varphi$ を与え、${\to}\mathrm{I}^1$ は $\neg \psi \to \varphi$ を与えます。ステップ $\mathrm{RAA}^2$ には RAA が必要です。その代わりに ${\to}\mathrm{I}^2$ を指定すると、$\neg \neg \varphi$ のみが返されます。
3. はい。 @def:pnd-intuitionistic では RAA のみが除外され、${\bot}\mathrm{E}$ は直観的論理の 9 つのルールの 1 つです。
:::

::: answer chk:pnd-derived-rules
1. $$ \dfrac{\dfrac{\neg \psi \quad \dfrac{\varphi \to \psi \quad [\varphi]^1}{\psi}\ {\to}\mathrm{E}}{\bot}\ {\to}\mathrm{E}}{\neg \varphi}\ {\to}\mathrm{I}^1 $$
2. @prop:pnd-move-assumption の左から右への方向を 2 回適用します。$\varphi, \psi \vdash \varphi \wedge \psi$ は $\varphi \vdash \psi \to \varphi \wedge \psi$ を与え、これは $\vdash \varphi \to (\psi \to \varphi \wedge \psi)$ を与えます。
3. いいえ、$\Gamma = \{p_1, p_2, \dots\}$ と $\varphi = p_1 \wedge \dots \wedge p_{11}$ にしましょう。 ${\wedge}\mathrm{I}$ の 10 ステップは $\Gamma \vdash \varphi$ になります。 10 個の式のサブセット $\Gamma_0$ には、$i \leq 11$ を含む $p_i$ の一部が欠落しています。 $p_i$ を false にし、他の変数を true にする代入は、$\Gamma_0$ を満たしますが、$\varphi$ は満たさないため、第 4 章の健全性定理により、$\Gamma_0 \nvdash \varphi$ が満たされます。
:::

::: answer chk:pnd-hilbert
1. H1、$\varphi = p \to q$ および $\psi = r$。
2. $\varphi \to \psi$、$\psi \to \chi$、$\varphi$ から、$\varphi$、$\varphi \to \psi$、$\psi$、$\psi \to \chi$、$\chi$ の行は、3 行目と 5 行目に法ポネンを持つヒルベルト導出です。 @thm:pnd-deduction は、$\varphi$ を右に移動します。
3. いいえ。@thm:pnd-hilbert-equivalent の証明では、H1、H2、および法ポネンを使用したヒルベルト導出は、RAA を使用せずに、@ex:pnd-h1、@ex:pnd-h2、および ${\to}\mathrm{E}$ を使用する自然演繹導出になります。したがって、$\vdash_{\mathrm{i}} \neg \neg p \to p$ が続き、@sec:pnd-classical はこれが偽であると述べています。
:::

::: answer chk:pnd-checking
1. `(impI 1 {p → (q → p)} (impI 2 {q → p} (hyp 1 {p})))`、@sec:pnd-checkingのテキスト。
2. 障害: $q$ にラベル 1 があるという仮定により、$p$ が放電されます。
3. いいえ、行 3 は行 2 と行 3 のボックス内にあり、そのボックスは行 4 が新しいボックスを開く前に終了します。行 5 はその外側にあり、行はその行自体のボックスまたは囲んでいるボックスの行のみを引用できます。
:::

## 演習

::: solution exr:pnd-derive-basic
1. $[p \wedge q]^1$ から、${\wedge}\mathrm{E}$ は $p$ を与え、${\vee}\mathrm{I}$ は $p \vee q$ を与え、${\to}\mathrm{I}^1$ は式を与えます。
2. $[q]^1$ および $[p]^2$ と仮定します。 $p \to (q \to r)$ および $p$ の ${\to}\mathrm{E}$ では $q \to r$ が得られ、$q$ では $r$ が得られます。次に、${\to}\mathrm{I}^2$ は $p \to r$ を与え、${\to}\mathrm{I}^1$ は $q \to (p \to r)$ を与えます。
3. $[p \to q]^1$、$[q \to r]^2$、$[p]^3$ と仮定します。 ${\to}\mathrm{E}$ を 2 ステップ実行すると、$q$ が得られ、次に $r$ が得られます。次に、${\to}\mathrm{I}^3$、${\to}\mathrm{I}^2$、${\to}\mathrm{I}^1$ が式を与えます。
4. 大前提 $p \vee p$ と 2 つのケース $[p]^1$ および $[p]^2$ を含む ${\vee}\mathrm{E}^{1, 2}$ (それぞれ $p$ の 1 ノード派生):
$$ \dfrac{p \vee p \quad [p]^1 \quad [p]^2}{p}\ {\vee}\mathrm{E}^{1, 2} $$
:::

::: solution exr:pnd-find-fault
1. ${\to}\mathrm{I}^1$ は $q$ を放電しますが、その前提にオープン ペア $(p, 1)$ があるため、ステップ 2 の条件は失敗します。ツリーは派生したものではありません。リーフ $p$ のラベル 0 は、$p$ からの $q \to (p \vee q)$ の派生です。
2. これは、$p \to q$ と $p$ から $q$ が得られる ${\to}\mathrm{E}$ のインスタンスではありません。ステップは後件を肯定するという誤謬であり、ツリーは派生ではありません。割り当て $p = 0$、$q = 1$ は $p \to q, q \nvDash p$ を示します。
3. ${\vee}\mathrm{E}$ では、両方のケースがルールの結論で終了する必要があります。 $[q]^2$ のケースは、$p$ ではなく、$p \vee q$ で終わるため、ツリーはルールのインスタンスでも派生でもありません。
4. 右のリーフ $p$ は ${\to}\mathrm{I}^1$ の前提の外にあるため、これを除外するルールはなく、括弧が間違っています。右葉が開いた木として、開いた仮定 $\{(p, 1)\}$ による導出です。 $\vdash (p \to p) \wedge p$ではなく、$p \vdash (p \to p) \wedge p$と表示されます。
:::

::: solution exr:pnd-open-assumptions
1. ルールの適用がないため、未解決の仮定は $(p \wedge q, 0)$ および $(r, 1)$ となり、ツリーには $p \wedge q, r \vdash p \wedge (r \vee s)$ が表示されます。
2. ${\vee}\mathrm{E}^{1, 2}$ は、最初の場合のみラベル 1 を排出し、2 番目の場合のみラベル 2 を排出します。大前提の $p \vee q$ はどちらにも存在しないため、$(p \vee q, 1)$ は開いたままとなり、ツリーには $p \vee q \vdash q \vee p$ が表示されます。
3. ${\to}\mathrm{I}^1$ がない場合、2 つの葉 $\varphi \wedge \psi$ は開いています。開いている仮定は $(\varphi \to (\psi \to \chi), 0)$ と $(\varphi \wedge \psi, 1)$ であり、ツリーには $\varphi \to (\psi \to \chi), \varphi \wedge \psi \vdash \chi$ が表示されます。
:::

::: solution exr:pnd-negation
1. $[\neg \neg \varphi]^1$ および $[\neg \psi]^2$ と仮定します。 $[\varphi]^3$ と $\varphi \to \psi$ からは $\psi$ が得られ、$\neg \psi$ からは $\bot$ が得られます。 ${\to}\mathrm{I}^3$ は $\neg \varphi$ を与えます。 $\neg \neg \varphi$ の場合、${\to}\mathrm{E}$ は $\bot$ になります。次に、${\to}\mathrm{I}^2$ は $\neg \neg \psi$、${\to}\mathrm{I}^1$ に式を与えます。
2. $[\varphi \leftrightarrow \neg \varphi]^1$ と仮定し、${\wedge}\mathrm{E}$ によって $\varphi \to \neg \varphi$ と $\neg \varphi \to \varphi$ を取得します。 $[\varphi]^2$ から、$\varphi \to \neg \varphi$ は $\neg \varphi$ を生成し、$\varphi$ を使用すると $\bot$ を取得します。 ${\to}\mathrm{I}^2$ は $\neg \varphi$ を与えます。次に、$\neg \varphi \to \varphi$ は $\varphi$ を与え、$\neg \varphi$ の派生の 2 番目のコピーは $\bot$ を与えます。 ${\to}\mathrm{I}^1$ は $\neg (\varphi \leftrightarrow \neg \varphi)$ になります。
3. $[\neg \varphi \wedge \neg \psi]^1$ と仮定します。 $\varphi \vee \psi$ で ${\vee}\mathrm{E}^{2, 3}$ を使用します。$[\varphi]^2$ の場合、${\wedge}\mathrm{E}$ は $\neg \varphi$ を与え、${\to}\mathrm{E}$ は $\bot$ を与えます。 $[\psi]^3$ の場合は $\neg \psi$ と同じです。次に、${\to}\mathrm{I}^1$ は $\neg (\neg \varphi \wedge \neg \psi)$ を与えます。

RAA を使用する導出はありません。
:::

::: solution exr:pnd-distributive
1. $\varphi \wedge (\psi \vee \chi)$ から、${\wedge}\mathrm{E}$ は $\varphi$ と $\psi \vee \chi$ を与えます。 $\psi \vee \chi$ で ${\vee}\mathrm{E}^{1, 2}$ を使用します。$[\psi]^1$ から、${\wedge}\mathrm{I}$ と $\varphi$ は $\varphi \wedge \psi$ を与え、${\vee}\mathrm{I}$ は論理和を与えます。 $[\chi]^2$の場合も同様です。逆に、$(\varphi \wedge \psi) \vee (\varphi \wedge \chi)$ で ${\vee}\mathrm{E}^{1, 2}$ を使用します。$[\varphi \wedge \psi]^1$ から、${\wedge}\mathrm{E}$ は $\varphi$ と $\psi$ を与え、${\vee}\mathrm{I}$ は $\psi \vee \chi$ を与え、${\wedge}\mathrm{I}$ は $\varphi \wedge (\psi \vee \chi)$ を与えます。 $[\varphi \wedge \chi]^2$の場合も同様です。
2. $\varphi \vee (\psi \wedge \chi)$ で ${\vee}\mathrm{E}^{1, 2}$ を使用します。 $[\varphi]^1$ から、${\vee}\mathrm{I}$ は $\varphi \vee \psi$ と $\varphi \vee \chi$ を与え、${\wedge}\mathrm{I}$ がそれらに加わります。 $[\psi \wedge \chi]^2$ から、${\wedge}\mathrm{E}$ と ${\vee}\mathrm{I}$ は同じ 2 つの式を与えます。逆に、${\wedge}\mathrm{E}$ は $\varphi \vee \psi$ と $\varphi \vee \chi$ を与えます。 ${\vee}\mathrm{E}^{1, 2}$ を $\varphi \vee \psi$ で使用します。 $[\varphi]^1$の場合、${\vee}\mathrm{I}$は$\varphi \vee (\psi \wedge \chi)$となります。 $[\psi]^2$ の場合、$[\varphi]^3$、${\vee}\mathrm{I}$ から $\varphi \vee \chi$ で ${\vee}\mathrm{E}^{3, 4}$ を使用します。 $[\chi]^4$、${\wedge}\mathrm{I}$と$[\psi]^2$で$\psi \wedge \chi$、${\vee}\mathrm{I}$がゴール。
:::

::: solution exr:pnd-linear
$\theta = (\varphi \to \psi) \vee (\psi \to \varphi)$と書きます。

1. $\varphi \vee \neg \varphi$ で ${\vee}\mathrm{E}^{1, 2}$ を使用します。 $[\varphi]^1$の場合、${\to}\mathrm{I}^3$は放電なしの$\psi \to \varphi$となり、${\vee}\mathrm{I}$は$\theta$となります。 $[\neg \varphi]^2$の場合、$[\varphi]^4$から$\bot$が得られ、次に${\bot}\mathrm{E}$によって$\psi$が得られ、次に${\to}\mathrm{I}^4$によって$\varphi \to \psi$が得られ、${\vee}\mathrm{I}$によって$\theta$が得られます。これは $\varphi \vee \neg \varphi \vdash \theta$ を示し、@prop:pnd-cut と @prop:pnd-excluded-middle を組み合わせると $\vdash \theta$ になります。
2. $[\neg \theta]^1$ と仮定します。 $[\varphi]^2$ から、${\to}\mathrm{I}^3$ は $\psi \to \varphi$ を与え、${\vee}\mathrm{I}$ は $\theta$ を与え、$\neg \theta$ を使用すると $\bot$ を取得します。 ${\to}\mathrm{I}^2$ は $\neg \varphi$ を与えます。 $[\varphi]^4$ と $\neg \varphi$ から $\bot$ が得られ、次に ${\bot}\mathrm{E}$ によって $\psi$ が得られ、${\to}\mathrm{I}^4$ によって $\varphi \to \psi$ が得られます。 ${\vee}\mathrm{I}$ では $\theta$ が得られ、$\neg \theta$ では $\bot$ が得られます。 $\mathrm{RAA}^1$ は $\theta$ を与えます。
3. それは、「雨が降る」と「7は素数」のように、関係のない2つの命題であっても、2つの命題の一方が他方を暗示していると述べています。ロジックでは、$\psi$ が true の場合は常に $\varphi \to \psi$ が true となり、$\psi$ が false の場合は常に $\psi \to \varphi$ が true になります。この章の意味は、各部分間のつながりを要求するものではありません。
:::

::: solution exr:pnd-iff
1. $[\varphi \leftrightarrow \psi]^1$ から、${\wedge}\mathrm{E}$ は $\varphi \to \psi$ と $\psi \to \varphi$ を与え、${\wedge}\mathrm{I}$ はそれらを別の順序で結合し、${\to}\mathrm{I}^1$ は式を与えます。
2. ${\wedge}\mathrm{E}$ は 4 つの意味を示します。 $[\varphi]^1$ から、${\to}\mathrm{E}$ の 2 ステップにより $\psi$ と $\chi$ が得られ、${\to}\mathrm{I}^1$ により $\varphi \to \chi$ が得られます。同様に、$\chi \to \varphi$、${\wedge}\mathrm{I}$ もそれらに加わります。
3. $\neg \varphi \to \neg \psi$ の場合: $[\neg \varphi]^1$ および $[\psi]^2$ を想定します。 $\psi \to \varphi$ は $\varphi$ を与え、$\neg \varphi$ は $\bot$ を与えます。 ${\to}\mathrm{I}^2$ は $\neg \psi$ と ${\to}\mathrm{I}^1$ に意味を与えます。 $\neg \psi \to \neg \varphi$の場合も同様に$\varphi \to \psi$を使用し、${\wedge}\mathrm{I}$と結合します。 RAA を使用するステップはありません。
:::

::: solution exr:pnd-fitch-to-tree
1. ツリーには $\vdash ((p \to q) \wedge (p \to r)) \to (p \to (q \wedge r))$ が表示されます。 $\alpha = (p \to q) \wedge (p \to r)$と書きます。 ${\wedge}\mathrm{I}$ の上の 2 つのブランチは次のとおりです。
$$ \dfrac{\dfrac{[\alpha]^1}{p \to q}\ {\wedge}\mathrm{E} \quad [p]^2}{q}\ {\to}\mathrm{E} \qquad \dfrac{\dfrac{[\alpha]^1}{p \to r}\ {\wedge}\mathrm{E} \quad [p]^2}{r}\ {\to}\mathrm{E} $$
$q \wedge r$ の下には ${\to}\mathrm{I}^2$ と ${\to}\mathrm{I}^1$ が続きます。行 1 と行 2 がそれぞれ 2 回引用され、それぞれ 2 つの葉を与えているため、ツリーには 9 行に 11 個のノードがあります。
2. 7 行: 1 $\varphi \to (\psi \to \chi)$、仮定します。 2 $\varphi \wedge \psi$、仮定します。 3 $\varphi$、${\wedge}\mathrm{E}$ 2; 4 $\psi \to \chi$、${\to}\mathrm{E}$ 1、3; 5 $\psi$、${\wedge}\mathrm{E}$ 2; 6 $\chi$、${\to}\mathrm{E}$ 4、5; 7 $(\varphi \wedge \psi) \to \chi$、${\to}\mathrm{I}$ [2、6]。 1 行目のボックスは、その仮定が開いたままであるため、閉じられることはありません。行 2 が 2 回引用されているため、ツリーには 8 つのノードがあります。
:::

::: solution exr:pnd-labels
1. 結果を $D'$ とします。 $D$ の帰納法によって、すべてのペアを一度に証明し、$D'$ は、$(\varphi, n)$ を $(\varphi, 0)$ に置き換えた $D$ の公開仮定である $D$ の結論を伴う導出であることを証明します。 1 ノード ツリーの場合、クレームはステップ 1 によって成立します。$D$ がルール $R$ と前提 $D_i$ で終わるものとします。 $R$が$i$内でラベル$n$の$\varphi$を放電すると、$D$では$D_i$のリーフ$(\varphi, n)$がオープンせず、$D_i$のままになります。他の前提では、$D$ で開いている葉 $(\varphi, n)$ は $D_i$ で開いており、帰納の仮説が当てはまります。ステップ 2 の条件は引き続き保持されます。つまり、ラベル $0$ を持つルールがないため、新しいペア $(\varphi, 0)$ は条件を満たさず、他のペアは変更されません。
2. パート 1 の証明は、$m$ が $D$ のどこにも存在しない場合、$0$ の代わりに新しいラベル $m$ に対して機能します。ここで、$L$ を $D$ のすべてのラベルよりも大きいラベルとします。 $D$ の帰納法により、$D$ を $L$ のルール ラベルで再ラベル付けします (すべて異なる)。開いたリーフはそのままにしておきます。前提条件 $D_i$ を持つルール $R$ では、$L$ を無限の素集合 $L_0, L_1, \dots, L_k$ に分割し、各 $D_i$ を $L_i$ のラベルで再ラベルします。次に、$R$ には $L_0$ から新しいラベルを選択し、${\vee}\mathrm{E}$ には 2 つの異なるラベルを選択します。 $R$ が前提 $i$ のラベル $n$ で $\psi$ を排出した場合、そのラベルを持つパート 1 により、$D_i$ のオープン リーフ $(\psi, n)$ のラベルを新しいラベル $R$ に変更します。結果は、同じ結論と同じ未解決の仮定を伴う導出になります。
3. $R$ をラベル $n$ を持つルールとし、$R$ が $n$ に名前を付けるという前提にリーフ $(\varphi, n)$ を置きます。他に $n$ というラベルを持つルールはないため、リーフと $R$ の間のルールはペアを削除せず、$R$ はペアを削除します。逆に、$n$ というラベルが付いたルールのみが $(\varphi, n)$ ペアを削除します。これは、名前が付けられているという前提でのみ行われるため、$R$ でなければなりません。
:::

::: solution exr:pnd-compute
1. 3 つの派生のテキストは以下のとおりです。チェッカーは、オープン仮定 $p \vee q$、なし、および $p \to (q \to r)$ を返します。
2. 開いた葉にラベル 0 があり、$q$ から $p \vee q$ へのステップに `orI2` がある場合、チェッカーはツリー 1 から 3 を拒否します。そのメッセージは、「仮定 p にラベル 1 があり、q を排出する」、「ルール impE は p を与えない」、および「ルール orE は p を与えない」です。これは、開いた仮定 $p$ を持つツリー 4 を受け入れ、空のリストを持つ `Derives` は、「開いた仮定 p がリストにありません」と報告します。
3. 18 ノード。行 1 は H2 のインスタンスであり、10 ノードを持つ @ex:pnd-h2 のツリーになります。行 2 と行 4 は H1 のインスタンスで、それぞれ 3 ノードのツリーになります。 3 行目と 5 行目では、${\to}\mathrm{E}$ のノードをそれぞれ 1 つ追加します。直接派生の $[\varphi]^1$ および ${\to}\mathrm{I}^1$ には 2 つのノードがあります。

```text
(orE 1 2 {q ∨ p} (hyp 0 {p ∨ q})
  (orI2 {q ∨ p} (hyp 1 {p})) (orI1 {q ∨ p} (hyp 2 {q})))

(impI 1 {((p → q) → p) → p} (raa 2 {p} (impE {⊥} (hyp 2 {¬p})
  (impE {p} (hyp 1 {(p → q) → p})
    (impI 3 {p → q} (botE {q} (impE {⊥} (hyp 2 {¬p}) (hyp 3 {p}))))))))

(impI 1 {(p ∧ q) → r} (impE {r}
  (impE {q → r} (hyp 0 {p → (q → r)}) (andE1 {p} (hyp 1 {p ∧ q})))
  (andE2 {q} (hyp 1 {p ∧ q}))))
```
:::

::: solution exr:pnd-deduce-bound
1. ケース 2 とケース 3 では、指定された導出の各行に 3 行が追加されます。ケース 1 では、$\varphi \to \varphi$ 行が再び引用される可能性があるため、最初に 5 行が追加され、その後は何も追加されません。 $c$ 行が仮定 $\varphi$ である場合、結果は $c \geq 1$ の場合は $3(m - c) + 5 \leq 3m + 2$ 行になり、$c = 0$ の場合は $3m$ 行になります。ちょうど 1 行が $\varphi$ である場合に、境界に達します。
2. 17 行、$3 \cdot 5 + 2$。 1行目から5行目は@ex:pnd-hilbert-identityの$p \to p$の派生です。 6 行目から 8 行目は $p \to q$、H1 インスタンス $(p \to q) \to (p \to (p \to q))$ および $p \to (p \to q)$ です。 9 行目から 11 行目は、H2 インスタンス $(p \to (p \to q)) \to ((p \to p) \to (p \to q))$、$(p \to p) \to (p \to q)$、および $p \to q$ です。 12行目から14行目は$q \to r$、$(q \to r) \to (p \to (q \to r))$、$p \to (q \to r)$です。 15行目から17行目は$(p \to (q \to r)) \to ((p \to q) \to (p \to r))$、$(p \to q) \to (p \to r)$、$p \to r$です。プログラム `Deduce` でも同じ行が表示されます。
3. $m_j$ が $j$ ステップ後の長さの場合、$m_j + 1 \leq 3 (m_{j-1} + 1)$、つまり $m_k \leq 3^k (m + 1) - 1$ になります。
:::

::: solution exr:pnd-hilbert-all
1. @thm:pnd-deduction の証明は、H1、H2、法ポネンのみを使用し、ケース 2 の各公理を扱います。新しい公理は公理であるため、同じ証明が機能します。
2. $\Gamma \vdash_{\mathrm{H}} \varphi$ の場合、@thm:pnd-hilbert-equivalent のように、各公理をその自然演繹導出で置き換え、法ポネンの各ステップを ${\to}\mathrm{E}$ で置き換えます。新しい公理には短い直感的な導出があります。最後に、$[\varphi \to \chi]^1$、$[\psi \to \chi]^2$、$[\varphi \vee \psi]^3$ を仮定し、それぞれのケースで ${\to}\mathrm{E}$ を使用して $\varphi \vee \psi$ で ${\vee}\mathrm{E}$ を使用し、3 つの仮定を解消します。逆に、@thm:pnd-hilbert-equivalent の証明の帰納を 4 つの場合に拡張します。 ${\wedge}\mathrm{I}$: $\Delta \vdash_{\mathrm{H}} \varphi$ と $\Delta \vdash_{\mathrm{H}} \psi$ から、公理 $\varphi \to (\psi \to \varphi \wedge \psi)$ と 2 段階の法ポネン。 ${\wedge}\mathrm{E}$ および ${\vee}\mathrm{I}$: 1 つの公理と 1 つのステップ。 ${\vee}\mathrm{E}$: $\Delta \vdash_{\mathrm{H}} \varphi \vee \psi$、$\Delta \cup \{\varphi\} \vdash_{\mathrm{H}} \chi$、$\Delta \cup \{\psi\} \vdash_{\mathrm{H}} \chi$があります。パート 1 では、$\Delta$ から $\varphi \to \chi$ と $\psi \to \chi$ が得られ、最後の 3 ステップの公理では $\chi$ が得られます。
:::

::: solution exr:pnd-cut-size
1. $k$ の各リーフは $D$ のコピーになるため、結果には $e - k + k d$ ノードが含まれます。
2. $E_i$ は、$\alpha_i$ および $p_{i-1}$ 上の ${\to}\mathrm{E}$ であり、$p_{i-1} \to p_i$、次に ${\to}\mathrm{E}$ と 2 番目のリーフ $p_{i-1}$ が得られます。 5 つのノードと 2 つのリーフ $p_{i-1}$ があります。 $N_i$ を $p_i$ の導関数のサイズとする。次に、$N_1 = 5$ と $N_i = 5 - 2 + 2 N_{i-1} = 2 N_{i-1} + 3$、つまり $N_n + 3 = 2 (N_{n-1} + 3)$ と $N_n = 2^{n+2} - 3$ です。
3. 最初に、他にオープンな仮定を持たずに $\alpha_i$ から $p_{i-1} \to p_i$ を導出します。6 ノードで、$\alpha_i$ と $[p_{i-1}]^1$ から $p_{i-1} \to p_i$ を取得し、2 番目の $[p_{i-1}]^1$ から $p_i$ を取得し、${\to}\mathrm{I}^1$ から $p_{i-1} \to p_i$ を取得します。次に、$p_{i-1}$ の導出による ${\to}\mathrm{E}$ の 1 ステップにより、$p_i$ が得られます。各ステップで 7 つのノードが追加され、$p_n$ の派生には $7n + 1$ ノードが含まれます。 2 回使用された式を含意の背後に置くと、$p_{i-1}$ の導出のコピーが 1 つ保持されます。
:::

::: solution exr:pnd-peirce-em
1. $[(\varphi \to \psi) \to \varphi]^1$ を想定し、$\varphi \vee \neg \varphi$ で ${\vee}\mathrm{E}^{2, 3}$ を使用します。ケース $[\varphi]^2$ はリーフ $\varphi$ です。 $[\neg \varphi]^3$ の場合、$[\varphi]^4$ から $\bot$ が得られ、次に ${\bot}\mathrm{E}$ によって $\psi$ が得られ、${\to}\mathrm{I}^4$ によって $\varphi \to \psi$ が得られ、仮定 1 により $\varphi$ が得られます。次に${\to}\mathrm{I}^1$。
2. $[\neg \neg \varphi]^1$ を想定し、$\varphi \vee \neg \varphi$ で ${\vee}\mathrm{E}^{2, 3}$ を使用します。 $[\varphi]^2$ のケースがリーフです。 $[\neg \varphi]^3$ の場合、${\to}\mathrm{E}$ は $\bot$ を与え、${\bot}\mathrm{E}$ は $\varphi$ を与えます。続いて${\to}\mathrm{I}^1$。
3. $\Gamma \cup \mathrm{EM} \vdash_{\mathrm{i}} \varphi$、$\Gamma \cup \mathrm{EM} \vdash \varphi$、および @prop:pnd-excluded-middle と @prop:pnd-cut の場合、派生で使用される $\mathrm{EM}$ の有限数のメンバーが削除されます。逆に、$\bot$ から $\psi$ の導出 $D$ までの導出の各ステップ $\mathrm{RAA}^n$ を、ラベル $m$ および $n$ を持つ ${\vee}\mathrm{E}$ に置き換えます。ここで、$m$ は新しいものです。
$$ \dfrac{\psi \vee \neg \psi \qquad [\psi]^m \qquad \dfrac{D}{\psi}\ {\bot}\mathrm{E}}{\psi}\ {\vee}\mathrm{E}^{m, n} $$
このルールは、$\neg \psi$ を $\mathrm{RAA}^n$ と同じリーフとして $D$ で放電し、リーフ $\psi \vee \neg \psi$ は開いたままになります。導出の帰納により、結果は $\Gamma \cup \mathrm{EM}$ からの $\varphi$ の直観的な導出になります。
:::

::: solution exr:pnd-glivenko-one
1. $[\neg (\neg \neg \varphi \to \varphi)]^1$ と仮定します。 $[\varphi]^2$ から、${\to}\mathrm{I}^3$ は放電なしの $\neg \neg \varphi \to \varphi$ を与え、仮定 1 では $\bot$ を取得します。 ${\to}\mathrm{I}^2$ は $\neg \varphi$ を与えます。 $[\neg \neg \varphi]^4$ と $\neg \varphi$ から $\bot$ が得られ、次に ${\bot}\mathrm{E}$ によって $\varphi$ が得られ、${\to}\mathrm{I}^4$ によって $\neg \neg \varphi \to \varphi$ が得られます。仮定 1 では、$\bot$ が得られ、${\to}\mathrm{I}^1$ から式が得られます。
2. $P$をパースの公式とし、$[\neg P]^1$と仮定します。 $[\varphi]^2$ から、${\to}\mathrm{I}^3$ は放電なしで $P$ を与えるので、$\bot$ が得られ、${\to}\mathrm{I}^2$ は $\neg \varphi$ を与えます。ここで、@prop:pnd-peirce の証明と同様に、$[\neg \varphi]^2$ という仮定の代わりにこの $\neg \varphi$ を使用して、$P$ を導出します。 ${\to}\mathrm{I}^4$ は $P$ を与えます。 $\neg P$ を使用すると $\bot$ が得られ、${\to}\mathrm{I}^1$ を使用すると $\neg \neg P$ が得られます。
3. @exr:pnd-linear のパート 2 の導出を取得し、その最後のステップ $\mathrm{RAA}^1$ を ${\to}\mathrm{I}^1$ に置き換えます。

各部分でのトリックは同じです。否定されたゴールから $\neg \varphi$ を導出し、古典的な導出では RAA を使用した $\neg \varphi$ を使用します。
:::

::: solution exr:pnd-gentzen
1. 接続詞として $\neg$ を使用するニュージャージー州では、$[\neg \varphi]^1$ と $[\varphi]^2$ から、${\neg}\mathrm{E}$ は $\bot$ を与え、${\to}\mathrm{I}^2$、${\to}\mathrm{I}^1$ は $\neg \varphi \to (\varphi \to \bot)$ を与えます。 $[\varphi \to \bot]^1$ と $[\varphi]^2$ から、${\to}\mathrm{E}$ は $\bot$ を与え、${\neg}\mathrm{I}^2$ は $\neg \varphi$ を与え、${\to}\mathrm{I}^1$ は $(\varphi \to \bot) \to \neg \varphi$ を与えます。したがって、$\neg \varphi$ と $\varphi \to \bot$ は相互に置き換えることができ、${\neg}\mathrm{I}$ と ${\neg}\mathrm{E}$ は、$\varphi \to \bot$ の ${\to}\mathrm{I}$ と ${\to}\mathrm{E}$ になります。 NJ のその他のルールは、RAA を除いたこの章のルールです。
2. パート 1 により、NK は $\Gamma \cup \mathrm{EM} \vdash_{\mathrm{i}} \varphi$ のときに $\Gamma$ から $\varphi$ を正確に導き出します。 @exr:pnd-peirce-em のパート 3 では、これは $\Gamma \vdash \varphi$ のときにも当てはまります。
3. 公理 $p \Rightarrow p$ から、$\neg$ のルールは $\Rightarrow p, \neg p$ を与えます。 $\neg p$ 上の $\vee$ のルールは $\Rightarrow p, p \vee \neg p$ を与え、$p$ では $\Rightarrow p \vee \neg p, p \vee \neg p$ を与えます。短縮すると $\Rightarrow p \vee \neg p$ になります。 $\neg$ のステップは、$p$ を右側に移動します。$\vee$ のルールがそれらに加わるまで、$p$ は $\neg p$ の横に留まる必要があります。右側の公式がせいぜい 1 つ、つまりゲンツェンの直観的微積分 LJ である場合、導出は 2 番目のステップで失敗します。
:::

::: solution exr:pnd-frege
1. $d \to (b \to a)$、$b$、および $d$ から、線 $d$、$d \to (b \to a)$、$b \to a$、$b$、$a$ は、2 段階の法ポネンによるヒルベルト導出です。 @thm:pnd-deduction を 3 回適用すると、$\vdash_{\mathrm{H}} (d \to (b \to a)) \to (b \to (d \to a))$ になります。その証明には、H1、H2、および法ポネンのみが使用されます。
2. $b \to a$、$a \to \bot$、$b$ から、2 段階の法則により $a$、次に $\bot$ が得られます。 @thm:pnd-deduction を 3 回使用すると、$(b \to a) \to ((a \to \bot) \to (b \to \bot))$ が得られます。これは、$\neg$ が $\cdot \to \bot$ と読み取られる 4 番目の公理です。 $a$ と $a \to \bot$ から、1 ステップで $\bot$ が得られ、2 ステップで $a \to ((a \to \bot) \to \bot)$ が得られ、つまり $a \to \neg \neg a$ になります。
3. 6 つの公理はそれぞれヒルベルト システムで導出可能です。1 番目、2 番目、5 番目は H1、H2、H3 のインスタンスであり、他の 3 つはパート 1 と 2 です。フレーゲの公理を使用した導出では、各公理行をヒルベルト導出で置き換え、法ポネンのステップを維持します。
:::

::: solution exr:pnd-glivenko
1. 最初のクレームでは、$[\neg \beta]^1$ と仮定します。 $[\alpha \to \beta]^2$ と $[\alpha]^3$ から $\beta$ を取得し、次に $\bot$ を取得します。 ${\to}\mathrm{I}^3$ は $\neg \alpha$ を与え、$\neg \neg \alpha$ は $\bot$ を与えます。 ${\to}\mathrm{I}^2$ は $\neg (\alpha \to \beta)$ を与え、$\neg \neg (\alpha \to \beta)$ は $\bot$ を与えます。次に${\to}\mathrm{I}^1$。 2 番目の場合は、$[\neg (\alpha \wedge \beta)]^1$ と仮定します。 $[\alpha]^2$ と $[\beta]^3$ から $\alpha \wedge \beta$ と $\bot$ を取得します。 ${\to}\mathrm{I}^3$ と $\neg \neg \beta$ は $\bot$ になります。 ${\to}\mathrm{I}^2$ と $\neg \neg \alpha$ は $\bot$ になります。次に${\to}\mathrm{I}^1$。 3 番目の場合、$[\bot]^1$ 上の ${\to}\mathrm{I}^1$ は $\bot \to \bot$ を与え、これは $\neg \bot$ となり、$\neg \neg \bot$ は $\bot$ を与えます。
2. $\Gamma^{*} = \{\neg \neg \gamma : \gamma \in \Gamma\}$ と書き、$D$ の帰納法により、$D$ の一連の開いた公式の主張を証明します。リーフ $\psi$ は $\neg \neg \psi \vdash_{\mathrm{i}} \neg \neg \psi$ を与えます。 ${\to}\mathrm{E}$ と ${\wedge}\mathrm{I}$ の場合はパート 1 を使用します。${\wedge}\mathrm{E}$ と ${\vee}\mathrm{I}$ の場合は、同じ方法で $\neg \neg (\alpha \wedge \beta) \vdash_{\mathrm{i}} \neg \neg \alpha$ と $\neg \neg \alpha \vdash_{\mathrm{i}} \neg \neg (\alpha \vee \beta)$ が得られます。 ${\bot}\mathrm{E}$ の場合、パート 1 の 3 番目のクレームは $\bot$ を示し、${\bot}\mathrm{E}$ は $\neg \neg \psi$ を示します。前提の $\beta$ とディスチャージされた $\alpha$ の ${\to}\mathrm{I}$ の場合、仮説により $\Gamma^{*}, \neg \neg \alpha \vdash_{\mathrm{i}} \neg \neg \beta$ が得られるため、$\Gamma^{*} \vdash_{\mathrm{i}} \neg \neg \alpha \to \neg \neg \beta$ になります。 $\neg \neg (\alpha \to \beta)$ を取得するには、$[\neg (\alpha \to \beta)]^1$ と仮定します。 $[\beta]^2$ から、${\to}\mathrm{I}$ は $\alpha \to \beta$ となり、したがって $\bot$ となり、${\to}\mathrm{I}^2$ は $\neg \beta$ になります。 $[\neg \alpha]^4$ と $[\alpha]^5$ から、$\bot$、次に $\beta$、次に ${\to}\mathrm{I}^5$ による $\alpha \to \beta$、そして $\bot$ が得られます。 ${\to}\mathrm{I}^4$ は $\neg \neg \alpha$ になります。次に $\neg \neg \beta$、$\neg \beta$ を使用すると $\bot$ になります。 ${\to}\mathrm{I}^1$終了。 $\alpha \vee \beta$ 上の ${\vee}\mathrm{E}$ と結論 $\chi$ の場合、仮説により $\neg \neg (\alpha \vee \beta)$、$\neg \neg \alpha \to \neg \neg \chi$、および $\neg \neg \beta \to \neg \neg \chi$ が得られます。 $[\neg \chi]^1$ と仮定します。 $[\alpha \vee \beta]^2$ のそれぞれの場合、$\alpha$ は @ex:pnd-negation によって $\neg \neg \alpha$ を与え、次に $\neg \neg \chi$ と $\bot$ を与えます。したがって、$\neg (\alpha \vee \beta)$、$\bot$、および ${\to}\mathrm{I}^1$ は $\neg \neg \chi$ になります。放電された $\neg \psi$ を備えた $\mathrm{RAA}$ の場合、仮説とパート 1 により $\Gamma^{*}, \neg \neg \neg \psi \vdash_{\mathrm{i}} \bot$ が得られるため、$\Gamma^{*} \vdash_{\mathrm{i}} \neg \neg \neg \neg \psi$ になります。 @chk:pnd-classical のパート 1、式 $\neg \psi$ では、$\neg \neg \psi$ が得られます。
3. $\Gamma = \emptyset$ の場合、パート 2 では次のようになります: $\vdash \varphi$ の場合、$\vdash_{\mathrm{i}} \neg \neg \varphi$。 $p \vee \neg p$ の場合、@fig:pnd-raa の正しいツリーである $\vdash_{\mathrm{i}} \neg \neg (p \vee \neg p)$ が与えられます。 @sec:pnd-classical は、$p \vee \neg p$ 自体は RAA なしでは導出できないと述べているため、一般に 2 つの否定は削除できません。
:::
