---
title: 反射原理
---

ZFC は、セクション 10.5 の議論によって、ZFC に矛盾がない限り、あるステージ $V_\alpha$ が ZFC 全体のモデルであることを証明できません。しかし、$V$ で当てはまる単一のステートメントは、多くの段階で当てはまります。これは**反映原理**であり、現在はそれを正確にしています。

::: definition def:cum-reflects (クラスは数式を反映します)
$M$ をクラス、$\varphi(x_1, \dots, x_n)$ を式とします。すべての $a_1, \dots, a_n \in M$ について、クラス $M$ は $\varphi$ を *反映*します。
$$
\varphi^M(a_1, \dots, a_n) \iff \varphi(a_1, \dots, a_n) 。
$$ {#eq:cum-reflects}
:::

したがって、$M$ のパラメーターの各選択について、$\varphi$ が $V$ と同じ真理値を $M$ に持つ場合、$M$ は $\varphi$ を反映します。推移クラスは、$\exists y \in x$ のように、量化子がすべて有界である各式を反映します。たとえば、各 $V_\alpha$ は「$x \subseteq y$」と「$x$ は推移的」を反映します。ステージ $V_{\omega + 1}$ は、「$x$ にはパワー セットがある」ことを反映していません。式は、$V$ の $\omega$ には当てはまりますが、$\mathcal{P}(\omega)$ は $V_{\omega + 1}$ には当てはまりません。

::: theorem thm:cum-reflection (反射原理)
$\varphi_1, \dots, \varphi_k$を式とします。各順序数 $\beta$ には、$V_\alpha$ が各 $\varphi_i$ を反映するような限界順序数 $\alpha > \beta$ があります。
:::

これはスキーマです。つまり、式の有限リストごとに ZF の 1 つの定理です。これはすべての式についての 1 つのステートメントではなく、@cor:cum-not-finite はそれがありえないことを示しています。

::: proof
$\varphi_i$ のすべての部分式をリストに追加し、$\forall$ を $\neg \exists \neg$ と書くこともできます。したがって、リストは部分式の下で閉じられており、その唯一の数量子は $\exists$ です。

リスト内の各式 $\exists y\, \psi(\bar x, y)$ および各タプル $\bar x$ について、$f_\psi(\bar x)$ を最小順序数 $\gamma$ とし、一部の $y$ が $\psi(\bar x, y)$ を持つ場合、一部の $y \in V_\gamma$ がそれを持ちます。 @thm:cum-foundation-hierarchy によって存在します。順序数 $\delta$ の場合、リスト内の各 $\psi$ および $V_\delta$ の各タプル $\bar x$ について、$g(\delta)$ を $\delta$ よりも大きく、$f_\psi(\bar x)$ よりも大きい最小の順序数とします。 $V_\delta$がセットになっているため、置き換えで存在します。 $\beta_0 = \beta$ と $\beta_{m+1} = g(\beta_m)$ とし、$\alpha = \sup_m \beta_m$ とします。したがって、$\alpha > \beta$ は極限順序数です。

ステージ $V_\alpha$ にはこの終了プロパティがあります。つまり、$\bar x \in V_\alpha$ と一部の $y$ が $\psi(\bar x, y)$ を持つ場合、一部の $y \in V_\alpha$ がそれを持ちます。実際、$\bar x$ は $V_{\beta_m}$ の中にあり、目撃者は $V_{\beta_{m+1}} \subseteq V_\alpha$ にあります。

次に、リストの公式を帰納法によって @eq:cum-reflects を証明します。 $V_\alpha$ と $V$ では原子式の意味は同じで、$\neg$ と $\wedge$ の手順は直接的です。 $\varphi = \exists y\, \psi$ にして、$\bar x \in V_\alpha$ とします。 $\varphi^{V_\alpha}(\bar x)$ の場合、$y \in V_\alpha$ には $\psi^{V_\alpha}(\bar x, y)$ があるため、帰納法により $\psi(\bar x, y)$、$\varphi(\bar x)$ になります。 $\varphi(\bar x)$ の場合、終了特性により、一部の $y \in V_\alpha$ には $\psi(\bar x, y)$ があり、帰納法により $\psi^{V_\alpha}(\bar x, y)$、そして $\varphi^{V_\alpha}(\bar x)$ になります。
:::

証明により、複数の $\alpha$ が得られます。すべての $\delta < \alpha$ に対する $g(\delta) < \alpha$ を含む各制限 $\alpha$ には、終了プロパティがあります。これらの $\alpha$ は、第 9 章のクラブのように、順順序数に制限がなく閉じたクラスを形成します。@fig:cum-reflection は、そのようなステージのクラブを描画します。

::: figure fig:cum-reflection {fig=f3-cum-reflection width=0.85}
クラブステージに映る式$\varphi$。順序数は右に進みます。証明の各シーケンス $\beta_0 < \beta_1 < \beta_2 < \dots$ は、カラーで限界 $\alpha$ まで上昇し、$V_\alpha$ は $\varphi$ を反映します。このようなステージの制限は、$\varphi$ にも反映されます。
:::

::: corollary cor:cum-not-finite (ZFC には有限の公理セットがありません)
ZFC が一貫している場合、ZFC の定理の有限リストは ZFC のすべての公理を証明できません。
:::

::: proof
$\sigma$ が ZFC の定理の有限リストの論理積であり、$\sigma$ が ZFC の各公理を証明するとします。 @thm:cum-reflection を $\sigma$ に適用する: ZFC は、一部の $V_\alpha$ が $\sigma$ を反映していることを証明します。 $\sigma$ が真であるため、ZFC は $V_\alpha$ で $\sigma$ が真であることを証明します。 $\sigma$ のモデルは ZFC のモデルであり、ZFC はこの事実を証明しています。したがって、ZFC は、セット $V_\alpha$ が ZFC のモデルであり、ZFC が一貫していることを証明します。 @thm:inc-second までに、ZFC が矛盾しています。
:::

したがって、分離と置換の公理スキーマは、有限の多くの場合に置き換えることができません。

::: check chk:cum-reflection
1. $V_\omega$ は「$x$ にはメンバーがいます」という式を反映していますか?それは「無限集合が存在する」ことを反映しているのでしょうか？
2. $\varphi$を「$x$ごとに、$x$のべき乗集合が存在する」とする。 $V_{\omega + \omega}$ において $\varphi$ は真ですか? $V_{\omega + \omega}$ は $\varphi$ を反映しますか?
3. @cor:cum-not-finite の証明では、ZFC が ZFC の一貫性を証明できないのはなぜですか?
:::
