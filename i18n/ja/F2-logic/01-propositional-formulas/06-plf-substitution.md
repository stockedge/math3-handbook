---
title: 代替品と代替品
---

F1 は、文字 $p$ と $q$ (@prop:de-morgan-logic) に対するド モルガンの法則 $\neg (p \wedge q) \equiv \neg p \vee \neg q$ を証明し、それを $p$ と $q$ の代わりにあらゆるステートメントに使用しました。 F1も式の一部を等価な部分で書き換えて、結果を等価として開始しました。このセクションでは、両方の手順が正しいことを証明します。 1つ目は置換、2つ目は置換です。

## 代用

::: definition def:plf-substitution (代用)
$\psi$ を式、$p$ を変数とします。式 $\varphi$ ごとに、式 $\varphi[\psi/p]$ は $\varphi$ の再帰によって定義されます。
$$ p[\psi/p] = \psi, \qquad q[\psi/p] = q \text{ for each variable } q \neq p, \qquad \bot[\psi/p] = \bot, $$
$$ (\neg \theta)[\psi/p] = \neg \theta[\psi/p], \qquad (\theta \circ \chi)[\psi/p] = (\theta[\psi/p] \circ \chi[\psi/p]) . $$
:::

::: lean def:plf-substitution
:::

つまり、$\varphi[\psi/p]$ は、$\varphi$ の各 $p$ が文字列 $\psi$ に置き換えられたものになります。たとえば、$(p \vee \neg p)[\psi/p]$ は $(\psi \vee \neg \psi)$ です。同様に、$\varphi[\psi_1/p_1, \dots, \psi_n/p_n]$ は、個別の変数 $p_1, \dots, p_n$ に対して、各 $p_i$ を同時に $\psi_i$ に置き換えます。これは、$n$ を次々と置換するのと同じではありません。$(p \wedge q)[q/p, p/q]$ は $(q \wedge p)$ になり、一方、$(p \wedge q)[q/p][p/q]$ は $(p \wedge p)$ になります。

$v$ の $\varphi[\psi/p]$ の値は、$p$ に $\psi$ の値を与える割り当ての $\varphi$ の値です。

::: lemma lem:plf-substitution-values (置換の値)
$v$ を真理の代入とし、$w$ を各変数 $q \neq p$ の $w(p) = \overline{v}(\psi)$ および $w(q) = v(q)$ との代入とします。次に、各式 $\varphi$ に対して $\overline{v}(\varphi[\psi/p]) = \overline{w}(\varphi)$ となります。
:::

::: proof
$\varphi$ の誘導により。 $\varphi = p$ の場合、両側は $\overline{v}(\psi)$ になります。 $\varphi$ が変数 $q \neq p$ の場合、両側は $v(q)$ になります。 $\varphi = \bot$ の場合は両方とも 0 です。$\varphi = \neg \theta$ の場合は、$\theta$ の仮説により $\overline{v}(\neg \theta[\psi/p]) = 1 - \overline{v}(\theta[\psi/p]) = 1 - \overline{w}(\theta) = \overline{w}(\neg \theta)$ になります。バイナリの場合は 2 つの部分で同じです。
:::

::: lean lem:plf-substitution-values
:::

::: proposition prop:plf-substitution (置換は結果を維持する)
$\Gamma \models \varphi$ の場合は、$\Gamma[\psi/p] \models \varphi[\psi/p]$。ここで、$\Gamma[\psi/p]$ は、$\gamma \in \Gamma$ の $\gamma[\psi/p]$ のセットです。特に、$\varphi$ がトートロジーである場合、$\varphi[\psi/p]$ もトートロジーです。
:::

::: proof
$v$ が $\Gamma[\psi/p]$ を満たすようにし、$w$ を @lem:plf-substitution-values のように定義します。各 $\gamma \in \Gamma$ について、補題は $\overline{w}(\gamma) = \overline{v}(\gamma[\psi/p]) = 1$ を与えます。したがって、$w$ は $\Gamma$ および $\overline{w}(\varphi) = 1$ を満たします。再び補題により、$\overline{v}(\varphi[\psi/p]) = \overline{w}(\varphi) = 1$。 2 番目のクレームは $\Gamma = \varnothing$ のケースです。
:::

::: lean prop:plf-substitution
:::

同じ証明は、$n$ 式を一度に置き換えても機能します。したがって、文字に関する F1 の各法則はすべての式に当てはまります。 $\models \neg (p \wedge q) \leftrightarrow (\neg p \vee \neg q)$ から、すべての $\varphi$ および $\psi$ に対して $\models \neg (\varphi \wedge \psi) \leftrightarrow (\neg \varphi \vee \neg \psi)$ が得られ、したがって $\neg (\varphi \wedge \psi) \equiv \neg \varphi \vee \neg \psi$ になります。文字の法則はスキームです。表を 1 回チェックするだけで、無限に多くのトートロジーが証明されます。

逆は失敗します。式 $(p \to q)[p/q]$ は $(p \to p)$ (トートロジー) ですが、$p \to q$ はトートロジーではありません。

## 交換

置換は式の一部を変更します。式 $\varphi$ とそのツリーの 1 つのノードを考えます。そのサブツリーは部分式 $\psi$ を与えます。そのサブツリーの代わりに、$\varphi$ には存在しない新しい変数 $p$ を置きます。結果を $\chi$ と呼びます。次に、$\varphi = \chi[\psi/p]$。$p$ は $\chi$ 内で 1 回だけ発生するため、正確にそのノードで発生します。この $\psi$ を $\psi'$ に置き換えると、$\chi[\psi'/p]$ が形成されます。

::: proposition prop:plf-replacement (交換)
$\chi$ を式、$p$ を変数とします。 $\psi \equiv \psi'$の場合は$\chi[\psi/p] \equiv \chi[\psi'/p]$。
:::

::: proof
$v$ を割り当てとします。 $\psi \equiv \psi'$ なので、$\overline{v}(\psi) = \overline{v}(\psi')$ があるため、$\psi$ と @lem:plf-substitution-values の $\psi'$ から構築された 2 つの割り当ては、同じ割り当て $w$ になります。補題により、$\overline{v}(\chi[\psi/p]) = \overline{w}(\chi) = \overline{v}(\chi[\psi'/p])$。これは各 $v$ に当てはまります。
:::

::: lean prop:plf-replacement
:::

::: example ex:plf-replacement (ド・モルガン氏に代わって)
$\varphi = \neg (p \wedge q) \to r$ にしましょう。その部分式 $\neg (p \wedge q)$ は $\neg p \vee \neg q$ と同等です。新しい変数 $s$ の $\chi = s \to r$ を使用すると、$\varphi = \chi[\neg (p \wedge q)/s]$ が得られ、@prop:plf-replacement は $\varphi \equiv (\neg p \vee \neg q) \to r$ になります。 @fig:plf-replacement は 2 つのツリーを示しています。それらは陰影付きのサブツリーのみが異なります。
:::

::: figure fig:plf-replacement {fig=f2-plf-replacement width=0.95}
ツリーでの置き換え。 $\varphi$ の陰影付きサブツリー $\psi = \neg (p \wedge q)$ は、同等のサブツリー $\psi' = \neg p \vee \neg q$ に置き換えられます。ツリーの残りの部分は変更されず、新しい式 $\varphi'$ は $\varphi$ と同等です。
:::

## 等価性による計算

置換と置換を組み合わせると、F1 が使用した式の代数が正当化されます。以下のチェーンの各ステップは、1 つの部分式を同等の部分式に置き換えます。使用される等価性は、文字を式で置き換えた F1 の法則 (@prop:implication-as-or、@prop:stmt-laws、@prop:de-morgan-logic) です。
$$ p \to (q \to r) \ \equiv \ \neg p \vee (\neg q \vee r) \ \equiv \ (\neg p \vee \neg q) \vee r \ \equiv \ \neg (p \wedge q) \vee r \ \equiv \ (p \wedge q) \to r . $$
$\equiv$ は式（6 章 F1）上の同値関係なので、最初と最後の式は等価です。最初のステップでは、@prop:implication-as-or を 2 回使用します。1 回目は式全体に、もう 1 回目は内部の $q \to r$ 部分に使用されます。第 2 章では、この代数をさらに詳しく説明します。式の同値クラスをブール代数の要素として扱います。

::: check chk:plf-substitution
1. $((p \to q) \vee \neg p)[\neg q / p]$ と $((p \to q) \vee \neg p)[q/p, p/q]$ を計算します。
2. 式 $(p \to q) \vee (q \to p)$ はトートロジーです。 @prop:plf-substitution は、$q$ の代わりに $\psi = (r \wedge s)$ に対してどのトートロジーを与えますか?
3. 一連の置換によって $\neg (p \to q) \equiv p \wedge \neg q$ を示します。
:::
