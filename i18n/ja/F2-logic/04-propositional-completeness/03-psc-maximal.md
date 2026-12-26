---
title: 最大の一貫したセット
---

割り当てにより各式が決定されます。このセクションでは、同じことを行う一連の式を示します。それらは一貫性があり、各 $\varphi$ に $\varphi$ または $\neg \varphi$ が含まれています。このようなセットは、1 つの割り当ての下で真となる式のセットのように動作し、リンデンバウムの補題では、一貫したセットはそれぞれ 1 つのセットの一部であると述べています。

## 最大の一貫したセット

::: definition def:psc-maximal-consistent (最大一貫性のある集合)
$\Gamma$ が一貫していて、各式 $\varphi \notin \Gamma$ についてセット $\Gamma \cup \{\varphi\}$ が矛盾している場合、数式のセット $\Gamma$ は **最大一貫性のあるセット** です。
:::

::: lean def:psc-maximal-consistent
:::

したがって、一貫性を失わずに $\Gamma$ に式を追加することはできません。一例は、割り当てから得られます。 $v$ を代入とし、$\Gamma_v$ を $\varphi$ と $\overline{v}(\varphi) = 1$ の式のセットとします。この場合、$v$ はそれを満たすので、$\Gamma_v$ は @cor:psc-satisfiable-consistent によって矛盾しません。 $\varphi \notin \Gamma_v$ の場合、$\overline{v}(\neg \varphi) = 1$、つまり $\neg \varphi \in \Gamma_v$、および $\Gamma_v \cup \{\varphi\}$ には、$\bot$ を導出する $\varphi$ と $\neg \varphi$ が含まれます。したがって、$\Gamma_v$ は最大の一貫性を持っています。 @sec:psc-completeness の真理補題は、各最大一貫集合がこの形式 (@exr:psc-maximal-is-assignment) であることを示しています。

::: proposition prop:psc-maximal-properties (最大整合集合の性質)
$\Gamma$ を最大の一貫したセットとする。すべての式 $\varphi$ および $\psi$:

1. $\Gamma \vdash \varphi$の場合は$\varphi \in \Gamma$。
2. $\bot \notin \Gamma$;
3. $\varphi$ と $\neg \varphi$ のちょうど 1 つが $\Gamma$ にあります。
4. $\varphi \in \Gamma$ および $\psi \in \Gamma$ の場合に限り、$\varphi \wedge \psi \in \Gamma$。
5. $\varphi \in \Gamma$ または $\psi \in \Gamma$ の場合に限り、$\varphi \vee \psi \in \Gamma$。
6. $\varphi \notin \Gamma$ または $\psi \in \Gamma$ の場合に限り、$\varphi \to \psi \in \Gamma$。
:::

::: proof
1. $\Gamma \vdash \varphi$ と $\varphi \notin \Gamma$ だとします。次に、最大値による $\Gamma \cup \{\varphi\} \vdash \bot$、カット (@prop:pnd-cut) により、一貫性に対して $\Gamma \vdash \bot$ が得られます。
2. $\bot \in \Gamma$の場合は$\Gamma \vdash \bot$。
3. 両方ではありません: $\varphi$ と $\neg \varphi$ は、${\to}\mathrm{E}$ によって $\bot$ を導出します。少なくとも 1 つ: $\varphi \notin \Gamma$ の場合、$\Gamma \cup \{\varphi\}$ は矛盾しているため、@prop:psc-consistent-iff のパート 3 による $\Gamma \vdash \neg \varphi$、およびパート 1 による $\neg \varphi \in \Gamma$。
4. $\varphi \wedge \psi \in \Gamma$ の場合、${\wedge}\mathrm{E}$ は $\Gamma \vdash \varphi$ と $\Gamma \vdash \psi$ を与え、パート 1 は両方を $\Gamma$ に置きます。逆に、${\wedge}\mathrm{I}$ は $\Gamma \vdash \varphi \wedge \psi$ を与えます。
5. $\varphi \in \Gamma$ または $\psi \in \Gamma$ の場合、${\vee}\mathrm{I}$ は $\Gamma \vdash \varphi \vee \psi$ になります。逆に、$\varphi \vee \psi \in \Gamma$とし、$\varphi \notin \Gamma$と$\psi \notin \Gamma$とする。パート 3、$\neg \varphi \in \Gamma$ および $\neg \psi \in \Gamma$ による。 ${\vee}\mathrm{E}$ を $\varphi \vee \psi$ に適用します。$[\varphi]^1$ の場合、${\to}\mathrm{E}$ と $\neg \varphi$ は $\bot$ を与え、$[\psi]^2$ の場合、${\to}\mathrm{E}$ と $\neg \psi$ は $\bot$ を与えます。したがって、$\Gamma \vdash \bot$ ですが、これは誤りです。
6. $\psi \in \Gamma$ の場合、排出葉なしの ${\to}\mathrm{I}$ は $\Gamma \vdash \varphi \to \psi$ になります。 $\varphi \notin \Gamma$ の場合、パート 3 により $\neg \varphi \in \Gamma$ になります。 $[\varphi]^1$ と $\neg \varphi$ から、${\to}\mathrm{E}$ は $\bot$ を与え、${\bot}\mathrm{E}$ は $\psi$ を与え、${\to}\mathrm{I}^1$ は $\varphi \to \psi$ を与えます。逆に、$\varphi \to \psi \in \Gamma$ と $\varphi \in \Gamma$ の場合、${\to}\mathrm{E}$ は $\Gamma \vdash \psi$ となるため、$\psi \in \Gamma$ になります。
:::

::: lean prop:psc-maximal-properties
:::

パート 3 ～ 6 を真理値表と比較してください。 「$\varphi \in \Gamma$」を「$\varphi$ は true」と読み替えます。次に、パート 3 は $\neg$ のテーブル、パート 4 は $\wedge$ のテーブル、パート 5 は $\vee$ のテーブル、パート 6 は $\to$ のテーブルです。パート 5 は、一般に整合性のあるセットで失敗するパートです。$\{p \vee q\}$ には論理和が含まれていますが、そのパートのいずれも含まれていません。

## リンデンバウムの補題

ここで、一貫したセットを最大の一貫したセットに拡大します。すべての式を 1 つずつ確認し、セットの一貫性が保たれたら各式を追加するという考え方です。このためには、リスト内の数式が必要です。

::: lemma lem:psc-formulas-countable (公式は数えられる)
すべての式の集合は可算無限です。したがって、各式が出現するリスト $\varphi_0, \varphi_1, \varphi_2, \dots$ があります。
:::

::: proof
各シンボルに自然数を与えます。$\bot$、$\neg$、$\wedge$、$\vee$、$\to$、$\leftrightarrow$、$($、および $)$ は $0$ ～ $7$ を取得し、変数 $p_i$ は $8 + i$ を取得します。シンボルから $\mathbb{N}$ へのこのマップは単射的です。すると、記号の列である各式は自然数の有限リストとなり、式が異なれば異なるリストが得られます。 @prop:card-finite-sequences では、これらのリストのセットが可算であるため、式のセットも可算です。各 $p_i$ が含まれるため、無限です。
:::

::: lean lem:psc-formulas-countable
:::

::: theorem thm:psc-lindenbaum (リンデンバウムの補題)
式の一貫した各セットは、最大の一貫したセットに含まれます。
:::

::: proof
$\Gamma$ を一貫性のあるものとし、$\varphi_0, \varphi_1, \dots$ を @lem:psc-formulas-countable のリストとする。再帰によってセット $\Gamma_n$ を定義します。
$$ \Gamma_0 = \Gamma, \qquad \Gamma_{n + 1} = \begin{cases} \Gamma_n \cup \{\varphi_n\} & \text{if } \Gamma_n \cup \{\varphi_n\} \text{ is consistent}, \\ \Gamma_n & \text{otherwise}. \end{cases} $$
$\Gamma^*$ をすべての $\Gamma_n$ の和集合とします。 $n$ の帰納法により、各 $\Gamma_n$ は一貫しています。$\Gamma_0$ は一貫しており、$\Gamma_{n + 1}$ は $\Gamma_n$ または定義による一貫したセットです。

$\Gamma^*$ は一貫しています。そうでない場合、$\Gamma^*$ の有限サブセット $\Delta$ は、@prop:psc-consistent-iff のパート 4 によって $\bot$ を導出します。 $\Delta$ の各式はいくつかの $\Gamma_n$ にあり、集合 $\Gamma_n$ は $n$ とともに増加します。したがって、そのような最大の $n$ の $\Delta \subseteq \Gamma_N$ を $N$ と呼びます。次に弱体化による$\Gamma_N \vdash \bot$ですが、これは誤りです。

$\Gamma^*$ が最大です。 $\varphi \notin \Gamma^*$にしましょう。次に、$\varphi = \varphi_n$、一部の $n$、および $\varphi_n \notin \Gamma_{n + 1}$。したがって、$\Gamma_n \cup \{\varphi_n\}$ は矛盾しており、弱体化することでより大きなセット $\Gamma^* \cup \{\varphi\}$ も矛盾します。
:::

::: lean thm:psc-lindenbaum
:::

**リンデンバウムの補題**は、「一貫性」から「それぞれの式を決定する」までのステップです。 @fig:psc-lindenbaum は、例の最初のステップに従います。

::: example ex:psc-lindenbaum-steps (最初のステップ)
$\Gamma = \{p \vee q, \neg p\}$ とし、リストを $p$、$\neg p$、$q$、$\neg q$、$q \to p$、$r$ で始めます。 $\Gamma_n \cup \{\varphi_n\}$ が一貫しているかどうかを判断するには、「一貫している」には @cor:psc-satisfiable-consistent を使用し、「一貫していない」には $\bot$ の派生を使用します。

1. $\Gamma \cup \{p\}$ には $p$ と $\neg p$ が含まれているため、一貫性がありません。 $p$ はスキップされます。
2. $\neg p$ はすでにセット内にあり、一貫性が保たれます。
3. $\Gamma \cup \{q\}$ は $p = 0$、$q = 1$ によって満たされます。 $q$が追加されました。
4. セットには $q$ が含まれるため、$\neg q$ はスキップされます。
5. $q \to p$ はスキップされます。$q$ を使用すると $p$ が与えられ、$\neg p$ を使用すると $\bot$ が与えられます。
6. $p = 0$、$q = 1$、$r = 1$ がセットを満たすため、$r$ が追加されます。

これらの手順を完了すると、セットには $q$ と $r$ が含まれ、$p$ は除外されます。 @sec:psc-completeness の割り当ての値は、$v(p) = 0$、$v(q) = 1$、$v(r) = 1$ の 3 つの変数に対して固定されています。
:::

::: figure fig:psc-lindenbaum {fig=f2-psc-lindenbaum width=0.95}
$\Gamma = \{p \vee q, \neg p\}$ に対するリンデンバウムの補題の証明の最初の 6 ステップ。各列はリストの 1 つの式です。追加された式はマークされ、その下の成長セットに加わります。スキップされた式には取り消し線が引かれ、その下に理由が示されます。 $\Gamma_0 \subseteq \Gamma_1 \subseteq \dots$ のセットは下部のバーを形成します。
:::

証明では $\Gamma^*$ が定義されていますが、それを計算する方法は提供されていません。 $\Gamma_n \cup \{\varphi_n\}$ が一貫しているかどうかを判断するには、$\bot$ の派生が存在するかどうかを知る必要があります。有限の $\Gamma$、@cor:psc-decidable の場合、次のセクションの @cor:psc-decidable は、真理値表がこれを決定し、各ステップを計算できることを示しています。無限の $\Gamma$ の場合、単一の計算では $\Gamma$ のすべてを調べることはできません。これは完全性には関係ありません。証明に必要なのは、$\Gamma^*$ が存在することだけです。

証明ではすべての式のリストを使用したため、数え切れないほど多くの変数があることを使用しました。 @sec:psc-zorn は、A2 の Zorn の補題を使用して変数セットの補題を証明します。第 2 章では、同じ方法で決定のリストを使用した可算ブール代数の限外フィルターを構築しました (@lem:bool-ultrafilter-exists)。

::: check chk:psc-maximal
1. $\Gamma$ を $p \in \Gamma$ および $q \notin \Gamma$ と最大限一致させます。 $\Gamma$ にあるのは、$p \to q$、$q \to p$、$\neg q$、$p \wedge \neg q$ のうちどれですか?
2. 最大一貫性のある集合は有限である可能性がありますか?
3. @ex:psc-lindenbaum-steps では、ステップ 7 は式 $q \wedge r$ をどのように処理しますか?
:::
