---
title: 一貫したセット
---

完全性は次のようになります: $\Gamma \models \varphi$ の場合は、$\Gamma \vdash \varphi$。対偶を証明します。 $\Gamma \nvdash \varphi$ の場合、$\varphi$ ではなく $\Gamma$ を満たす割り当て、つまり $\Gamma \cup \{\neg \varphi\}$ を満たす割り当てを見つける必要があります。このセクションでは、仮説 $\Gamma \nvdash \varphi$ を集合 $\Gamma \cup \{\neg \varphi\}$ のプロパティ、つまり一貫性のあるプロパティに変換します。

## 一貫性

::: definition def:psc-consistent (一貫したセット)
**一貫した数式セット**は、$\Gamma$ と $\Gamma \nvdash \bot$ のセットです。 $\Gamma$ と $\Gamma \vdash \bot$ のセットは矛盾しています。
:::

::: lean def:psc-consistent
:::

一貫性は導出のプロパティであり、充足可能性 (@def:plf-satisfiable) は代入のプロパティです。セット $\{p, p \to q, \neg q\}$ は矛盾しています。最初の 2 つの式から ${\to}\mathrm{E}$ は $q$ を与え、${\to}\mathrm{E}$ と $\neg q = q \to \bot$ は $\bot$ を与えます。 $\bot$ は各割り当ての下で値 $0$ を持ち、健全性は $\nvdash \bot$ を与えるため、空のセットは一貫しています。次の命題は、一貫性と導出可能性を結びつける事実を集めたものです。

::: proposition prop:psc-consistent-iff (一貫性と導出可能性)
式の各セット $\Gamma$ と各式 $\varphi$ について:

1. $\Gamma$ は、各式 $\psi$ に対して $\Gamma \vdash \psi$ の場合にのみ矛盾します。
2. $\Gamma \cup \{\neg \varphi\}$ が一貫している場合に限り、$\Gamma \nvdash \varphi$。
3. $\Gamma \cup \{\varphi\}$ は、$\Gamma \vdash \neg \varphi$ の場合にのみ矛盾します。
4. $\Gamma$ は、$\Gamma$ の各有限サブセットが一貫している場合にのみ一貫しています。
:::

::: proof
1. $\Gamma \vdash \bot$ の場合、${\bot}\mathrm{E}$ は $\psi$ ごとに $\Gamma \vdash \psi$ を与えます。その逆は$\psi = \bot$の場合です。
2. $\Gamma \cup \{\neg \varphi\} \vdash \bot$ だとします。 @prop:pnd-move-assumption の証明のように、開いた葉 $\neg \varphi$ に新しいラベル $n$ を付け、$\mathrm{RAA}^n$ を適用します。これにより、$\Gamma \vdash \varphi$ が得られます。逆に$\Gamma \vdash \varphi$とします。 $\varphi$ とリーフ $\neg \varphi$ ($\varphi \to \bot$) の導出から、ルール ${\to}\mathrm{E}$ は $\bot$ を与えます。ということで$\Gamma \cup \{\neg \varphi\} \vdash \bot$。
3. @prop:pnd-move-assumption、$\Gamma \cup \{\varphi\} \vdash \bot$ とは、$\Gamma \vdash \varphi \to \bot$ の場合および $\varphi \to \bot$ が $\neg \varphi$ の場合に限ります。
4. $\Gamma \vdash \bot$ の場合、@prop:pnd-finite-assumptions による有限 $\Gamma_0 \subseteq \Gamma$ の場合は $\Gamma_0 \vdash \bot$。逆に、有限サブセットが $\bot$ を導出する場合、弱体化 (@prop:pnd-weakening) によって $\Gamma$ も導出されます。
:::

::: lean prop:psc-consistent-iff
:::

パート 2 は、完全性の証明でルール RAA が入る唯一の場所です。これは矛盾による証明の正式な形式です。$\varphi$ を導出するには、$\neg \varphi$ が $\bot$ につながることを示します。 RAA がないとパート 2 は失敗し、値 $0$ と $1$ の完全性も失敗します。 @prop:psc-peirce-not-intuitionistic により、トートロジー $p \vee \neg p$ には直観的な導出はありません。

## 満足のいく一貫性のある

::: corollary cor:psc-satisfiable-consistent (満足可能な集合は一貫している)
充足可能な式の各セットは一貫しています。
:::

::: proof
$v$ が $\Gamma$ を満たすようにします。 $\Gamma \vdash \bot$の場合、$\Gamma \models \bot$×@thm:psc-soundnessなので、$\overline{v}(\bot) = 1$となります。しかし、$\overline{v}(\bot) = 0$。
:::

::: lean cor:psc-satisfiable-consistent
:::

したがって、セット $\{p_n \to p_{n + 1} : n \in \mathbb{N}\}$ は一貫しています。各変数の値 $1$ による代入はそれを満たします。ここでは、1 つの代入ですべての式が処理されるため、無限集合は問題を引き起こしません。 @cor:psc-satisfiable-consistentのコンバースはハードな方向性であり、完成度の核となります。

::: proposition prop:psc-completeness-form (完全性の 2 つの形式)
一貫した式のセットがそれぞれ充足可能であると仮定します。次に、$\Gamma \models \varphi$ は、各セット $\Gamma$ および各式 $\varphi$ に対して、$\Gamma \vdash \varphi$ を意味します。
:::

::: proof
$\Gamma \nvdash \varphi$ だとします。 @prop:psc-consistent-iff のパート 2 では、$\Gamma \cup \{\neg \varphi\}$ は一貫しているため、仮説によれば、一部の $v$ はそれを満たします。この $v$ は $\Gamma$ を満たし、$\varphi$ に値 $0$ を与えるため、$\Gamma \not\models \varphi$ になります。
:::

::: lean prop:psc-completeness-form
:::

完全性の証明の残りの部分では、一貫したセット $\Gamma$ に対する満足のいく割り当てが構築されます。代入によって各変数が決定され、したがって各式も決定されます。各 $\varphi$ について、$\varphi$ または $\neg \varphi$ が true になります。一貫したセットでは何も決定する必要はありません。セット $\{p \vee q\}$ は一貫していますが、$p$ も $\neg p$ も含まれておらず、どちらも派生しません。次のセクションでは、各式が決定されるまで一貫したセットを拡大し、その後割り当てを読み取ることができます。

::: check chk:psc-consistent
1. $\{p \to q, q \to r, p, \neg r\}$ は一貫していますか?導出または代入を与えます。
2. $\Gamma$ が一貫している場合、$\Gamma \cup \{\varphi\}$ と $\Gamma \cup \{\neg \varphi\}$ の両方が一貫していないことはできないことを示します。
3. $\Gamma = \{p_0\} \cup \{p_n \to p_{n + 1} : n \in \mathbb{N}\}$ にしましょう。 $\Gamma$ のどの有限部分集合から $p_3$ が導出されますか?
:::
