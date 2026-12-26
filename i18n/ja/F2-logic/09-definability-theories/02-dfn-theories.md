---
title: 理論
---

第 6 章では、理論は任意の文のセット (@def:fnd-consistent-theory) でした。 2 つの異なるセットに同じモデルが含まれている場合、それらは同じことを言います。このセクションでは、理論の概念を選択された公理から独立させ、理論が各文をいつ決定するかを尋ねます。

## 演繹的に閉じられた理論

$\mathcal{L}$ の文の集合 $\Sigma$ に対して、$\operatorname{Cn}(\Sigma)$ を $\mathcal{L}$ と $\Sigma \models \sigma$ の文の集合 $\sigma$ とし、$\operatorname{Mod}(\Sigma)$ を $\Sigma$ のモデルのクラスとします。健全性と完全性により、$\Sigma \models \sigma$ は $\Sigma \vdash \sigma$ (@thm:henk-completeness) の場合に正確に当てはまります。したがって、$\operatorname{Cn}(\Sigma)$ は、$\Sigma$ が導出する一連の文でもあります。

::: definition def:dfn-theory (演繹的に閉じられた理論)
$T$ 理論は、$\sigma$ と $T \models \sigma$ が $T$ にあるとき、つまり $\operatorname{Cn}(T) = T$ のとき**演繹的に閉じられます**。集合 $\Sigma$ は、$\operatorname{Cn}(\Sigma) = \operatorname{Cn}(T)$ のときの理論 $T$ の *公理* の集合です。
:::

各 $\Sigma$ について、セット $\operatorname{Cn}(\Sigma)$ は演繹的に閉じられます。 $\Sigma$ のモデルは $\operatorname{Cn}(\Sigma)$ の各文を満たすため、$\Sigma$ と $\operatorname{Cn}(\Sigma)$ は同じモデルを持ち、したがって同じ結果になります。 1 つの理論に対する 2 セットの公理には同じモデルがあります。したがって、演繹的に閉じられた理論はモデルのクラスによって決定され、逆に問題となるのは、どのクラスの構造がこのように生じるかということです。

::: definition def:dfn-axiomatizable (公理化可能なクラス)
$\mathcal{L}$ 構造のクラス $\mathcal{K}$ は、文のセット $\Sigma$ に対して $\mathcal{K} = \operatorname{Mod}(\Sigma)$ の場合、**公理可能**です。有限の $\Sigma$ で済む場合、それは *有限公理可能*です。
:::

有限の公理セットは、その要素の結合、つまり 1 つの文で置き換えることができます。線形順序は $\{<\}$ で、次の 3 つの文によって有限公理化可能です。
$$
\forall x \, \neg (x < x) , \qquad \forall x \, \forall y \, \forall z \, ((x < y \wedge y < z) \to x < z) , \qquad \forall x \, \forall y \, (x < y \vee (x = y \vee y < x)) 。
$$
フィールドは、第 8 章のセット $F$ によって有限公理化可能です。特性 $0$ のフィールドはクラス $\operatorname{Mod}(F \cup \{\neg \chi_n : n \geq 1\})$ を形成します。これは、公理化可能ですが、有限公理化可能ではありません (@exr:lsk-char-zero)。有限構造のクラスは公理化できません (@prop:lsk-finite-not-axiomatizable)。

$K$ の係数を持つ少なくとも $1$ 次の各多項式の根が $K$ にある場合、体 $K$ は *代数的に閉じられます*。各 $n \geq 1$ について、これは 1 つの文です:
$$
\alpha_n = \forall y_0 \, \cdots \, \forall y_{n - 1} \, \exists x \, (x^n + y_{n - 1} \cdot x^{n - 1} + \cdots + y_1 \cdot x + y_0 = 0) ,
$$
ここで、$x^k$ は、$k$ 因数 $x$ の積を省略します。主要な係数で除算できるため、モニック多項式で十分です。 $\mathrm{ACF}$ を $\operatorname{Cn}(F \cup \{\alpha_n : n \geq 1\})$、代数的閉体の理論とします。素数 $p$ の場合は、$\mathrm{ACF}_p = \operatorname{Cn}(\mathrm{ACF} \cup \{\chi_p\})$ とし、$\mathrm{ACF}_0 = \operatorname{Cn}(\mathrm{ACF} \cup \{\neg \chi_n : n \geq 1\})$ とします。体 $\mathbb{C}$ は、代数学の基本定理による $\mathrm{ACF}_0$ のモデルです。

## 構造理論

::: definition def:dfn-theory-of-structure (構造理論)
**構造の理論** $\mathfrak{A}$ は、$\mathfrak{A} \models \sigma$ と $\mathcal{L}$ のすべての文 $\sigma$ の集合 $\operatorname{Th}(\mathfrak{A})$ です。構造体のクラス $\mathcal{K}$ の場合、$\operatorname{Th}(\mathcal{K})$ は、$\mathcal{K}$ の各メンバーで真となる文のセットです。
:::

::: lean def:dfn-theory-of-structure
:::

第 8 章ではすでに $\operatorname{Th}(\mathfrak{A})$ が使用されています。これは演繹的に閉じています。$\operatorname{Th}(\mathfrak{A}) \models \sigma$ の場合、$\operatorname{Th}(\mathfrak{A})$ のモデルである $\mathfrak{A}$ は $\sigma$ を満たすため、$\sigma \in \operatorname{Th}(\mathfrak{A})$ になります。同様に、$\operatorname{Th}(\mathcal{K})$ も演繹的に閉じられます。 $\mathcal{K} = \operatorname{Mod}(\Sigma)$の場合は$\operatorname{Th}(\mathcal{K}) = \operatorname{Cn}(\Sigma)$。

## 完全な理論

::: definition def:dfn-complete-theory (完全な理論)
理論 $T$ は、モデルと、各文の $\sigma$、$\mathcal{L}$、$T \models \sigma$、または $T \models \neg \sigma$ を持っているときに **完全** です。
:::

::: lean def:dfn-complete-theory
:::

完全な理論では、そのモデルについて、文で尋ねることができる未解決の疑問が残りません。演繹的に閉じられた完全な理論には、各文 $\sigma$ に対して、$\sigma$ と $\neg \sigma$ のうちの 1 つが正確​​に含まれます。

::: proposition prop:dfn-th-complete (構造理論が完成した)
各構造 $\mathfrak{A}$ に対して、理論 $\operatorname{Th}(\mathfrak{A})$ が完成します。
:::

::: proof
構造 $\mathfrak{A}$ は $\operatorname{Th}(\mathfrak{A})$ のモデルです。各文 $\sigma$、$\mathfrak{A} \models \sigma$ または $\mathfrak{A} \models \neg \sigma$、@def:fol-satisfaction のいずれか。したがって、$\sigma$ または $\neg \sigma$ は $\operatorname{Th}(\mathfrak{A})$ 内にあり、$\operatorname{Th}(\mathfrak{A})$ はそれを伴います。
:::

::: lean prop:dfn-th-complete
:::

::: proposition prop:dfn-complete-iff-equivalent (完全な理論と基本的な同等性)
$T$ にモデルを持たせます。次に、$T$ のいずれかの 2 つのモデルが基本的に同等である場合にのみ、$T$ が完成します。その場合は$T$の各機種$\mathfrak{A}$の$\operatorname{Cn}(T) = \operatorname{Th}(\mathfrak{A})$となります。
:::

::: proof
$T$ を完全なものとし、$\mathfrak{A}$ と $\mathfrak{B}$ を $T$ のモデルとする。文 $\sigma$ の場合、$T \models \sigma$ の場合は両方の構造が $\sigma$ を満たし、$T \models \neg \sigma$ の場合はどちらも満たしません。したがって、これらは同じ文、つまり $\mathfrak{A} \equiv \mathfrak{B}$ を満たします。

逆に、$T$ の任意の 2 つのモデルが要素的に同等であるとし、モデル $\mathfrak{A}$ を修正します。 $\operatorname{Cn}(T)$ の各文は $\mathfrak{A}$ に成り立つので、$\operatorname{Cn}(T) \subseteq \operatorname{Th}(\mathfrak{A})$ になります。 $\mathfrak{A} \models \sigma$にしましょう。 $T$の各モデル$\mathfrak{B}$には$\mathfrak{B} \equiv \mathfrak{A}$があるので、$\mathfrak{B} \models \sigma$となります。つまり、$T \models \sigma$、および$\operatorname{Th}(\mathfrak{A}) \subseteq \operatorname{Cn}(T)$です。現在は $\operatorname{Cn}(T) = \operatorname{Th}(\mathfrak{A})$、@prop:dfn-th-complete で完成です。
:::

::: lean prop:dfn-complete-iff-equivalent
:::

線形次数の理論は完全ではありません。最小の要素があるという文 $\exists x \, \forall y \, (x = y \vee x < y)$ は、$(\mathbb{N}, <)$ では true、$(\mathbb{Z}, <)$ では false になります。場の理論も完全ではありません。$\chi_2$ は $\mathbb{F}_2$ では成り立ちますが、$\mathbb{Q}$ では成り立ちません。 @fig:dfn-theory-models は 2 つの状況を示しています。

::: figure fig:dfn-theory-models {fig=f2-dfn-theory-models width=0.95}
左：完全理論$T$のモデル。それらは同形である必要はありませんが、すべて同じ文を満たすため、基本的に等価な構造の 1 つのクラスを形成します。右: 線形次数理論のモデル。最小要素があるという文 $\sigma$ はそれらを 2 つのクラスに分割するため、$\sigma$ も $\neg \sigma$ も公理に従いません。
:::

完全な理論には 2 番目の特性があり、F5 により正確になります。プログラムがその要素を次々に出力するときに、一連の文が *リスト可能* になるとします。 $T$ を公理のリスト可能なセットで完成させましょう。各導出は有限オブジェクトであるため、プログラムは公理からのすべての導出をリストできます。特定の $\sigma$ については、$\sigma$ または $\neg \sigma$ の派生が表示されるまで待機し、$T$ と @thm:henk-completeness が完全になることにより、そのうちの 1 つが実際に表示されます。したがって、プログラムは、$\sigma$ ごとに、$T \models \sigma$ かどうかを決定します。

::: remark rem:dfn-complete-decidable (完全な理論は決定可能である)
可算言語でリスト可能な公理セットを備えた完全な理論は決定可能です。プログラムは文ごとにそれが結果であるかどうかを決定します。 F5 はプログラムの定義でこれを証明します。
:::

::: check chk:dfn-theories
1. $\mathcal{L} = \{<\}$ にしましょう。空の文集合は演繹的に閉じられているのでしょうか? $\operatorname{Cn}(\emptyset)$とは何ですか?
2. $\operatorname{Th}(\mathbb{Z}, <)$は完成しましたか？線形次数の理論は完成したのでしょうか?
3. $T \subseteq T'$ とします。ここで、$T$ は完了し、$T'$ にはモデルがあります。 $\operatorname{Cn}(T') = \operatorname{Cn}(T)$ を表示します。
:::
