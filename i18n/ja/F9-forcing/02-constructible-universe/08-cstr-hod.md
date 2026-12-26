---
title: 序数から定義可能
---

ZF のモデル内で選択したモデルを取得する 2 番目の方法はありますか?選択は各セットの順番を求めます。順序数には最初から順序があります。そこで、順序数で名前を付けることができるセットを集めてみましょう。 $A$ の各要素に名前があり、その名前に順序がある場合、$A$ にも順序があります。

$\omega_1$ という数字には、「数えられない最小の順序数」という名前があります。セット $\mathcal{P}(\omega)$、パラメーター $\omega + 5$ を持つセット $V_{\omega + 5}$、および名前「$x = \gamma$」とパラメーター $\gamma$ を持つ各順序数 $\gamma$ も同様です。名前はパラメータとして有限個の順序数を含む式であり、$\mathbf{V}$ の 1 つのセットにのみ当てはまります。

## すべての名前に対応する 1 つの式

難点があります。集合論の言語では「$x$ に対してのみ正しい式 $\varphi$ がある」とは言えません。これもタルスキーの定理によって、$\mathbf{V}$ の真理は定義できないからです。しかし、集合 $V_\beta$ の真理は集合間の関係です。したがって、一部の $V_\beta$ で機能する名前のみを調べます。

::: definition def:cstr-od (序数定義可能、HOD)
順序数 $\beta$、数式のコード $\varphi$、および順序数 $\gamma_1, \dots, \gamma_k < \beta$ があり、$x$ が $V_\beta$ の唯一の要素である場合、セット $x$ は **順序定義可能なセット** です。
$$ (V_\beta, \in) \models \varphi[x, \gamma_1, \dots, \gamma_k] . $$ {#eq:cstr-od}
これらのセットのクラスを $\mathrm{OD}$ と書きます。 $x$ と $\operatorname{TC}(x)$ のすべての要素が順序定義可能である場合、集合 $x$ は **遺伝的に順序定義可能な集合 ** です。これらのセットのクラスを $\mathbf{HOD}$ と書きます。
:::

どちらのクラスもパラメータなしの数式で与えられます。次の補題は、何も失われていないことを示しています。

::: lemma lem:cstr-od-meaning (V の名前)
$\varphi(x, z_1, \dots, z_k)$を式とします。 ZF は、$\gamma_1, \dots, \gamma_k$ が順序数で、$x$ が $\varphi(x, \gamma_1, \dots, \gamma_k)$ との唯一のセットである場合、$x \in \mathrm{OD}$ を証明します。
:::

::: proof
反射原理 (@thm:cum-reflection) により、$V_\beta$ が $\varphi$ を反映するような、$x, \gamma_1, \dots, \gamma_k \in V_\beta$ を持つ極限順序 $\beta$ が存在します。 $y \in V_\beta$にしましょう。この場合、$(V_\beta, \in) \models \varphi[y, \bar{\gamma}]$ は $\varphi(y, \bar{\gamma})$ と等価であり、これは $y = x$ にのみ当てはまります。
:::

反対に、@eq:cstr-od 自体が集合論の公式です。順序数 $\beta$ と $\gamma_1, \dots, \gamma_k$、およびコード $\varphi$ から、$\mathbf{V}$ 内の $x$ に名前を付けます。コードは $V_\omega$ のセットなので、数値 $n$ の場合は $d(n)$ となり、$n$ も順序数です。

## 定義可能なすべての順序数セットのリスト

順序数の有限シーケンスを順序付けします。まず最大のエントリを比較し、次に長さを比較し、次に左から右のエントリを比較します。例えば、
$$ (3, 1) < (0, 5) < (5, 0) < (0, 0, 5) < (\omega) . $$
空のシーケンスが最初に来ます。これは良い順序です。実際、空ではないシーケンスのクラスでは、まず最大値が最小のものを取得し、次に長さが最小のものを取得します。次に、最も小さい最初のエントリ、最も小さい 2 番目のエントリなどを採用します。各順序数 $\mu$ について、最大 $\mu$ のシーケンスがセットを形成します。したがって、指定されたシーケンスより前のシーケンスがセットを形成し、すべてのシーケンスを順序数で数えることができます。 $s_\xi$ を番号 $\xi$ のシーケンスとします。

$n < \omega$ とコード $d(n) = \varphi$ を持つ $s_\xi = (\beta, n, \gamma_1, \dots, \gamma_k)$ とし、ちょうど 1 つの $x \in V_\beta$ が @eq:cstr-od を満たすと仮定します。次に、$E(\xi) = x$ にします。それ以外の場合はすべて、$E(\xi) = \emptyset$ とします。したがって、$E$ は順序数に関するクラス関数であり、パラメーターのない式で与えられます。
$$ \mathrm{OD} = \{E(\xi) : \xi \in \mathbf{Ord}\} . $$ {#eq:cstr-list}
ここで、$\emptyset$ は順序数で定義できるため、2 番目のケースでは何も追加されません。

::: theorem thm:cstr-hod (HODはZFCのモデルです)
ZF は、$\mathbf{HOD}$ が内部モデルであり、選択公理が $\mathbf{HOD}$ で真であることを証明します。
:::

これは、ZFC の公理ごとに 1 つの定理を含むスキーマです。

@fig:cstr-hod は、このモデルがどこにあるかを示します。

::: figure fig:cstr-hod {fig=f9-cstr-hod width=0.95}
$\mathbf{L} \subseteq \mathbf{HOD} \subseteq \mathbf{V}$ の 3 つのクラス。 ZFC は、2 つの包含のうちの 1 つが等しいかどうかを判断しません。右側の表は、何が可能かを示しています。
:::

::: proof
*テスト。* $\operatorname{TC}(x) = x \cup \bigcup_{y \in x} \operatorname{TC}(y)$ 以降、$x \in \mathrm{OD}$ および $x \subseteq \mathbf{HOD}$ の場合に限り、セット $x$ は $\mathbf{HOD}$ に含まれます。したがって、$\mathbf{HOD}$ は推移的です。順序数 $\gamma$ は $\mathrm{OD}$ 内にあり、その要素は順序数です。つまり、帰納法により $\mathbf{Ord} \subseteq \mathbf{HOD}$ となります。

*便利な要素。* 順序数 $\beta$ ごとに、集合 $H_\beta = V_\beta \cap \mathbf{HOD}$ が $\mathbf{HOD}$ にあります。これは $\mathbf{HOD}$ のサブセットであり、パラメーター $\beta$ を使用した式「$x = V_\beta \cap \mathbf{HOD}$」によって名前が付けられます。

@prop:absm-axiom-testsのテストを使用します。拡張性と基礎は真実であり、$\omega \in \mathbf{HOD}$です。

*ペアリング、ユニオン、冪集合、交換。* いずれの場合も、$\mathbf{HOD}$ の特定の要素を含む $\mathbf{HOD}$ の 1 つの要素が必要です。ペアリングの場合は、$a$ と $b$ です。結合の場合、それらは $\bigcup A$ の要素であり、パワー セットの場合、それらは $\mathcal{P}(A) \cap \mathbf{HOD}$ の要素です。置換の場合、これらは、$A$ の要素 $x$ に対して数式で与えられる値 $y \in \mathbf{HOD}$ です。いずれの場合も、それらは $\mathbf{V}$ でセットを形成するため、それらのランクは制限されており、一部の $\beta$ についてはすべて $H_\beta$ になります。

*分離。* $A, p_1, \dots, p_m \in \mathbf{HOD}$ にして、$S = \{x \in A : \varphi^{\mathbf{HOD}}(x, p_1, \dots, p_m)\}$ にしてください。次に$S \subseteq A \subseteq \mathbf{HOD}$。セット $A$ および $p_1, \dots, p_m$ は $\mathrm{OD}$ 内にあるため、一部の順序数については $A = E(\xi_0)$ および $p_i = E(\xi_i)$ になります。その場合、$S$ は $y$ を含む唯一のセットになります。
$$ \forall x\ \bigl(x \in y \leftrightarrow x \in E(\xi_0) \wedge \varphi^{\mathbf{HOD}}(x, E(\xi_1), \dots, E(\xi_m))\bigr) . $$
$\mathbf{HOD}$ と $E$ はパラメータのない式で与えられるため、これはパラメータ $\xi_0, \dots, \xi_m$ を持つ式です。つまり、@lem:cstr-od-meaningでは$S \in \mathrm{OD}$、テストでは$S \in \mathbf{HOD}$になります。

*選択* $A \in \mathbf{HOD}$ にしましょう。 $x \in A$ の場合、$\nu(x)$ を $E(\xi) = x$ を持つ最小順序の $\xi$ とします。 $x \in \mathrm{OD}$ 以降、存在します。関数 $\nu = \{(x, \nu(x)) : x \in A\}$ は 1 対 1 です。その要素は $\mathbf{HOD}$ の要素のペアであるため、$\mathbf{HOD}$ 内にあります。 $A = E(\xi_0)$ を使用すると、順序数の $\xi_0$ から $\nu$ という名前を付けることができます。つまり、$\nu \in \mathrm{OD}$、および$\nu \in \mathbf{HOD}$です。 $\mathbf{HOD}$ では、$A$ から順序数への注入であり、適切な順序の $A$ が得られます。したがって、$\mathbf{HOD}$ の各セットは $\mathbf{HOD}$ で適切な順序を持ち、@thm:cho-equivalence までに選択公理がそこで真になります。
:::

これにより、選択した公理が ZF に対して一貫しているという 2 番目の証明が得られます。クラス $\mathbf{HOD}$ で @thm:absm-relative-consistency を使用します。証明には、絶対性、段階、または新しい階層のための反映は必要ありません。短いので、アイデアひとつで完成します。その代償として、$\mathbf{HOD}$ については $\mathbf{L}$ よりも知識が少ないということです。 $\mathbf{HOD}$ の $\mathcal{P}(\omega)$ のサイズについては何もわかりません。

::: example ex:cstr-hod-reals (実数のセット)
セット $\mathbb{R} = \mathcal{P}(\omega)$ はパラメータなしで順序数で定義できます。 $\mathbf{HOD}$にありますか？テストによると、これは各実数が順序数で定義可能な場合にのみ当てはまります。 $\mathbf{HOD}$ の実数には順序があり、定義可能です。$\nu(x)$ と $\nu(y)$ を比較します。したがって、$\mathbb{R} \in \mathbf{HOD}$ は、$\mathbb{R}$ に定義可能な適切な順序があることを意味します。

順序数を省略して、パラメーターのない名前を持つセットを要求すると、これを 1 つの式として書くことはできません。 ZF の各モデルで 1 つの式がこれを実行したとします。名前は数えられるほどしかありません。したがって、数え切れないほど多くの順序数を含むモデルでは、一部の順序数には名前がありません。最も少ないものには名前が付けられます。
:::

## インクルージョンについてわかっていること

$\mathbf{HOD}$はインナーモデルなので、@thm:cstr-minimalの$\mathbf{L} \subseteq \mathbf{HOD}$。 $\mathbf{V} = \mathbf{L}$ の場合、3 つのクラスはすべて等しいことになります。他のケースについては強制法する必要があるため、ここではそれらのみを述べます。

- $\mathbf{L} = \mathbf{HOD} \ne \mathbf{V}$は可能です。 $\mathbf{HOD}$ が依然として $\mathbf{L}$ [@fuchshamkinsreitz2015] である、同次強制法による拡張 $\mathbf{L}[G]$ があります。このような拡張では、順序数を含む数式は新しい順序数のセットを選択できません。
- $\mathbf{L} \ne \mathbf{HOD} = \mathbf{V}$は可能です。各セットを関数 $\kappa \mapsto 2^\kappa$ の値に書き込むことで、順序数から名前を取得できます。証明は [@fuchshamkinsreitz2015] にあり、アイデアは [@mcaloon1971] に遡ります。

したがって、「$\mathbf{V} = \mathbf{HOD}$」はZFCが決定したものではありません。この文の ZF は選択公理を証明し、関数 $E$ は $\mathbf{V}$ の定義可能な順序さえ与えます。 $\mathbf{V} = \mathbf{L}$ という文は、$\mathbf{L}$ では true になります。 $\mathbf{V} = \mathbf{HOD}$ は $\mathbf{HOD}$ で真ですか? @exr:cstr-hod-hod は、$\mathbf{L}$ の証明がどこで切れるかを尋ねます。

この巻のセクション 6.8 では、$\mathbf{HOD}$ のアイデアが新しい場所で使用されています。そこでは、集合には順序数と、すべてではないが一部の新しい実数が付けられており、集合が形成するモデルでは選択が失敗します。

::: check chk:cstr-hod
1. $\mathbf{HOD}$ では、素数の集合など、有限の記述を持つそれぞれが実数になるのはなぜですか?
2. $x, y \in \mathrm{OD}$ にしましょう。 $\{x, y\}$ と $x \cup y$ が $\mathrm{OD}$ にあることを示します。 $x$の各要素は$\mathrm{OD}$にありますか？
3. シーケンス $(2)$、$(0, 2)$、$(1, 1)$、$(2, 0)$、および $(0, 0, 1)$ を注文します。
4. @lem:cstr-od-meaning の証明では、定理が 1 つではなく、式ごとに定理が与えられるのはなぜですか?
:::
