---
title: 単数枢機卿
---

イーストンの定理は、単数 $\kappa$ の $2^\kappa$ については何も述べていません。製品には$\kappa$のコーディネートはありません。どれくらいの自由が残っていますか？

## 特異な枢機卿の力

$\kappa$ を単数基数とします。前と同様、$2^{<\kappa}$ は $\mu < \kappa$ の $2^\mu$ の上限です。 ZFCでは、
$$ 2^\kappa = (2^{<\kappa})^{\operatorname{cf}(\kappa)} . $$ {#eq:東単数パワー}
これを確認するには、$\theta = \operatorname{cf}(\kappa)$ とし、$\kappa$ を $\alpha < \theta$ の基数 $\kappa_\alpha < \kappa$ の最高値とします。集合 $X \subseteq \kappa$ は、シーケンス $(X \cap \kappa_\alpha)_{\alpha < \theta}$ によって決定されます。このようなシーケンスは最大でも $(2^{<\kappa})^\theta$ 個あります。反対方向では、$(2^{<\kappa})^\theta \le (2^\kappa)^\theta = 2^\kappa$。

したがって、関数を $\operatorname{cf}(\kappa)$ から $2^{<\kappa}$ までカウントする必要があります。 Easton のモデルでは、これらの機能は小さな下部から来ています。

::: proposition prop:east-singular (イーストンのモデルにおける特異な枢機卿)
$M[G]$ を @thm:east-easton と同様にし、$\kappa$ を単数基数とし、$M[G]$ で計算された $\rho = 2^{<\kappa}$ とします。次に $M[G]$ で
$$ 2^\kappa = \begin{cases} \rho & \text{if } \operatorname{cf}(\rho) > \kappa, \\ \rho^+ & \text{if } \operatorname{cf}(\rho) \le \kappa . \end{cases} $$
最初のケースは、$\mu < \kappa$ の値 $2^\mu$ が $\mu$ 以降一定である場合にのみ発生します。
:::

::: proof
$\theta = \operatorname{cf}(\kappa)$ にしましょう。これは、$\kappa$ 以下の通常の基数であり、$M$ と $M[G]$ でも同じです。まず、$M[G]$ の $\theta$ から $\rho$ までの関数を数えます。 @cor:east-low では、それらはすべて $M[G^{\le \theta}]$ になります。 @thm:east-easton の証明は、$|\mathbb{P}^{\le \theta}|$ が $M$ にあり、最大でも基数 $\nu$、つまり $M[G]$ の $2^\theta$ であることを示しています。つまりせいぜい$\rho$です。

*名前* 私たちは $M$ で働いています。 $M[G^{\le \theta}]$ の $\theta$ から $\rho$ までの関数は、単純な形式の名前が付けられています。各 $\xi < \theta$ には最大 $\theta$ のサイズのアンチチェーンが必要で、その各要素には $\rho$ 未満の値が必要です。これは、$\theta \times \theta$ から $\mathbb{P}^{\le \theta} \times \rho$ までの関数です (アンチチェーンは繰り返しでリストできます)。最大でも $\rho^\theta$ 個です。したがって、$M[G]$ の $\rho^\theta$ は、せいぜい $M$ の基数 $\rho^\theta$ です。 $M$ および @prop:cof-gch-powers の GCH では、$\theta < \operatorname{cf}(\rho)$ の場合は $\rho$、$\operatorname{cf}(\rho) \le \theta$ の場合は $\rho^+$ になります。 $\theta < \kappa \le \rho$に注意してください。

*2 つのケース* 私たちは $M[G]$ で働いています。 @eq:east-singular-power によって、$\rho \le 2^\kappa = \rho^\theta \le \rho^+$ になります。共終の法則では $\operatorname{cf}(2^\kappa) > \kappa$ となります。 $\operatorname{cf}(\rho) \le \kappa$ の場合は $2^\kappa \ne \rho$、つまり $2^\kappa = \rho^+$ になります。 $\operatorname{cf}(\rho) > \kappa$ の場合は $\theta < \operatorname{cf}(\rho)$、カウントは $2^\kappa \le \rho$ になります。

*$\operatorname{cf}(\rho) > \kappa$ はいつですか?* $\mu_0 \le \mu < \kappa$ を含むすべての $\mu$ に対して $2^\mu = \rho$ の場合、これらすべての $\mu$ に対して $\operatorname{cf}(\rho) > \mu$ になります。つまり$\operatorname{cf}(\rho) \ge \kappa$。基本的な $\operatorname{cf}(\rho)$ は正規ですが、$\kappa$ は正規ではないので、$\operatorname{cf}(\rho) > \kappa$ になります。値がある場所から一定でない場合、$\rho$ は $\alpha < \theta$ の値 $2^{\kappa_\alpha}$ の最高値であり、そのいずれでもありません。ということで$\operatorname{cf}(\rho) = \theta \le \kappa$。
:::

したがって、$2^\kappa$ は、$\kappa$ より下の値を考慮した場合、2 つの法則が許可する最小値となります。

::: example ex:east-aleph-omega (ℵ_ω の 2 つの値)
*最初のモデル* すべての $n \in \omega$ を $E(\aleph_n) = \aleph_{n + 2}$ とします。次に$\rho = 2^{<\aleph_\omega} = \sup_n \aleph_{n + 2} = \aleph_\omega$。その共同ファイナリティは $\aleph_0$ です。ということで$2^{\aleph_\omega} = \aleph_{\omega + 1}$。 GCH は $\aleph_n$ ごとに失敗し、$\aleph_\omega$ で維持されます。

*2 番目のモデル。* すべての $n \in \omega$ を $E(\aleph_n) = \aleph_{\omega + 1}$ とします。次に$\rho = \aleph_{\omega + 1}$。その共終性は $\aleph_\omega$ より大きいため、$2^{\aleph_\omega} = \aleph_{\omega + 1}$ になります。 $\aleph_{\omega + 1}$ の代わりに $E(\aleph_n) = \aleph_{\omega + 5}$ を使用すると、$2^{\aleph_\omega} = \aleph_{\omega + 5}$ (右の @fig:east-singular) が得られます。
:::

::: figure fig:east-singular {fig=f9-east-singular width=0.92}
$\aleph_\omega$ の値。左: 値 $2^{\aleph_n} = \aleph_{n + 2}$ は $\aleph_\omega$ まで上がりますが、その共終性は小さすぎます。つまり、$2^{\aleph_\omega}$は一段階上です。右: 値は定数、$2^{\aleph_n} = \aleph_{\omega + 5}$、および $2^{\aleph_\omega}$ は同じ基数です。
:::

## 特異枢機卿仮説

単数の $\kappa$ には、@thm:cof-power-cof による $\kappa^{\operatorname{cf}(\kappa)} > \kappa$ と $\kappa^{\operatorname{cf}(\kappa)} \ge 2^{\operatorname{cf}(\kappa)}$ があります。 2 番目の境界が小さい場合、$\kappa^+$ が可能な最小値になります。

::: definition def:east-sch (特異基数仮説)
**特異基数仮説** (略して SCH) では、$\kappa$ が $2^{\operatorname{cf}(\kappa)} < \kappa$ を持つ特異基数である場合、$\kappa^{\operatorname{cf}(\kappa)} = \kappa^+$ になります。
:::

一部の書籍では別の形式が使用されています。$\kappa$ が単数の強い制限基数の場合は、$2^\kappa = \kappa^+$ です。 SCH はこの形式を暗示します。 $\kappa$ が強力な制限基数である場合、$2^{\operatorname{cf}(\kappa)} < \kappa$ および $2^{<\kappa} = \kappa$ になります。したがって、@eq:east-singular-power は $2^\kappa = \kappa^{\operatorname{cf}(\kappa)} = \kappa^+$ になります。 2 番目の形式は強い制限基数についてのみ述べており、それが最初の形式を暗示しているとは主張しません。

::: proposition prop:east-sch-models (Easton モデルの SCH)
GCH は SCH を意味します。 $M[G]$ が @thm:east-easton と同じである場合、SCH は $M[G]$ で true になります。
:::

::: proof
最初のクレームは @prop:cof-gch-powers のパート 2 です。 2 番目の場合、$M[G]$ では $\kappa$ を単数形にし、$\theta = \operatorname{cf}(\kappa)$ と $M[G]$ では $2^\theta < \kappa$ とします。最後の証明と同様に、$M[G]$ の $\theta$ から $\kappa$ までのすべての関数は、$M[G^{\le \theta}]$ と $|\mathbb{P}^{\le \theta}| \le 2^\theta < \kappa$ にあります。したがって、それらの番号は最大でも $M$ の基数 $\kappa^\theta$ です。 $M$ の GCH では、これは $\kappa^+$ です。 @thm:cof-power-cofでもそれ以下ではありません。
:::

したがって、GCH のモデル上で Easton 製品を使用して SCH を false にすることはできません。 SCH は ZFC の定理ですか?

## シルバーの定理

1974 年にジャック シルバーは特異基数に関する ZFC の定理を発表しました。

::: theorem thm:east-silver (シルバー)
$\kappa$ を不可算の共終性の単数基数とする。無限基数 $\mu < \kappa$ ごとに $2^\mu = \mu^+$ の場合は、$2^\kappa = \kappa^+$ になります。
:::

したがって、数えられない共同終局性の単一の基数が GCH が失敗する最初の場所になることは決してありません。たとえば、すべての $\alpha < \omega_1$ が $2^{\aleph_\alpha} = \aleph_{\alpha + 1}$ の場合は、$2^{\aleph_{\omega_1}} = \aleph_{\omega_1 + 1}$ になります。

Silver の最初の証明では、汎用のウルトラパワー [@silver1975] が使用されました。固定集合 [@baumgartnerprikry1976] のみを使用する Baumgartner と Prikry の証明を示します。アイデアはこれです。サブセット $X \subseteq \kappa$ は、その最初の部分 $X \cap \kappa_\alpha$ によって記述されます。 $\kappa$ 以下の GCH では、$\alpha$ で可能な部品は $\kappa_\alpha^+$ のみです。したがって、$X$ は、小さな値を持つ $\operatorname{cf}(\kappa)$ 上の関数になります。 2 つの異なるセットは、どこかで異なる 2 つの機能を提供します。このプロパティを持つ関数はいくつ存在できますか? 2 つの補題が答えを提供するため、最初に読むときにその証明をスキップできます。

このセクションの残りの部分では、次の点を修正します。

- $\kappa$ は、$\theta = \operatorname{cf}(\kappa) > \omega$ および各 $\mu < \kappa$ の $2^\mu < \kappa$ を持つ単数基数です。
- $(\kappa_\alpha)_{\alpha < \theta}$ は、最高値 $\kappa$ を持つ無限基数の増加シーケンスです。それは*連続*: $\kappa_\alpha = \sup_{\beta < \alpha} \kappa_\beta$、各限界$\alpha < \theta$です。限界ステップで最高値を取る場合、コファイナルシーケンスからそれを取得します。 $\alpha < \theta = \operatorname{cf}(\kappa)$ であるため、これらの最高値は $\kappa$ を下回ります。

ドメイン $\theta$ を持つ 2 つの関数 $f$ および $g$ は、セット $\{\alpha < \theta : f(\alpha) = g(\alpha)\}$ が $\theta$ (@fig:east-silver) で制限されている場合、*ほぼ互いに素です*。 2 人の異なるメンバーがいる場合、家族はほとんど切り離されています。

::: figure fig:east-silver {fig=f9-east-silver width=0.9}
単数基数以下のほぼ独立した関数。横軸は $\theta = \operatorname{cf}(\kappa)$ で、灰色の階段の高さは $\kappa_\alpha$ です。関数 $f$ (ドット) と $g$ (リング) は、左側のいくつかの場所で一致しますが、破線以降のどこにも一致しません。固定セットでは、$f$ は 1 つの固定高さ $\kappa_\beta$ より下に留まります。
:::

::: lemma lem:east-small-values (小さな集合の値)
$F$ を、各 $\alpha$ のドメイン $\theta$ および $f(\alpha) \in A_\alpha$ を持つ関数 $f$ のほぼ素のファミリーとする。セット $S = \{\alpha < \theta : |A_\alpha| \le \kappa_\alpha\}$ が $\theta$ で静止している場合は、$|F| \le \kappa$ になります。
:::

::: proof
$\alpha \in S$ については、$\kappa_\alpha$ への単射関数の下で $A_\alpha$ をそのイメージで置き換えます。関数 $f \in F$ はそれに伴って変化しますが、それらはほとんど切り離されたままです。したがって、$\alpha \in S$ に対して $A_\alpha \subseteq \kappa_\alpha$ を想定できます。 $\theta$ より下の極限順序数はクラブを形成します。したがって、$S$ のすべての極限順順序数の集合 $S'$ も定常です。

*1 つの関数。* $f \in F$ と $\alpha \in S'$ にします。次に$f(\alpha) < \kappa_\alpha = \sup_{\beta < \alpha} \kappa_\beta$。したがって、少なくとも $r(\alpha) < \alpha$ と $f(\alpha) < \kappa_{r(\alpha)}$ が存在します。関数 $r$ は $S'$ に対して回帰的です。 Fodor の補題 (@thm:club-fodor) により、すべての $\alpha \in T_f$ に対して、固定セット $T_f \subseteq S'$ と $r(\alpha) = \beta_f$ を備えた $\beta_f < \theta$ が存在します。したがって、$f$ は、すべての $\alpha \in T_f$ に対して 1 つの基数 $f(\alpha) < \kappa_{\beta_f}$ によって $T_f$ に制限されます。

*すべての関数。* $f$ を $(T_f, f \restriction T_f)$ ペアに送信します。このマップは単射的です。 $f$ と $g$ が同じペアを持つ場合、それらは $\theta$ では無制限である定常セット $T_f$ に同意します。 $F$ はほとんど素であるため、$f = g$ になります。次に、ペアを数えます。最大で $2^\theta$ セット $T_f$ があります。 1 セットの $T$ と 1 つの $\beta < \theta$ には、$T$ から $\kappa_\beta$ までの最大 $\kappa_\beta^\theta$ 機能があります。 $\mu$ を $\kappa_\beta$ と $\theta$ の大きい方とします。次に$\kappa_\beta^\theta \le 2^\mu < \kappa$。したがって、ペアの数は最大でも $2^\theta \cdot \theta \cdot \kappa = \kappa$ です。
:::

関数が $\kappa_\alpha^+$ 値を取ることができる場合、Fodor の補題を直接使用することはできません。重要なのは、機能を相互に比較することです。 1 つの関数 $f$ より下では、$\kappa_\alpha^+$ より下の順序数には最大でも $\kappa_\alpha$ の先行関数があるため、各 $\alpha$ にはほとんどスペースがありません。

::: lemma lem:east-next-values (次のサイズのセットの値)
$F$ を、各 $\alpha$ のドメイン $\theta$ および $f(\alpha) \in A_\alpha$ を持つ関数 $f$ のほぼ素のファミリーとする。セット $S = \{\alpha < \theta : |A_\alpha| \le \kappa_\alpha^+\}$ が $\theta$ で静止している場合は、$|F| \le \kappa^+$ になります。
:::

::: proof
前と同様に、$\alpha \in S$ に対して $A_\alpha \subseteq \kappa_\alpha^+$ を想定できます。 $f \in F$ と固定セットの場合は $T \subseteq S$ にしましょう
$$ F_{f, T} = \{g \in F : g(\alpha) \le f(\alpha) \text{ for all } \alpha \in T\} , \qquad F_f = \bigcup_T F_{f, T} . $$

*$F_f$ は小さいです。* $\alpha \in T$ の場合、値 $g(\alpha)$ と $g \in F_{f, T}$ はセット $\{\gamma : \gamma \le f(\alpha)\}$ にあります。サイズは $f(\alpha) < \kappa_\alpha^+$ なので、最大でも $\kappa_\alpha$ です。したがって、@lem:east-small-values をファミリー $F_{f, T}$ に適用すると、$|F_{f, T}| \le \kappa$ が得られます。最大で $2^\theta < \kappa$ セット $T$ が存在するため、$|F_f| \le \kappa$ になります。

*$F$ は大きすぎません。* $|F| > \kappa^+$ と仮定します。 $F' \subseteq F$をサイズ$\kappa^+$のセットとする。ユニオン $\bigcup_{f \in F'} F_f$ のサイズは最大 $\kappa^+ \cdot \kappa = \kappa^+$ です。つまり、$f \in F'$ を持つ $F_f$ には存在しない $g \in F$ があります。

$f \in F'$ にしましょう。次に、$g \notin F_f$ は、$\{\alpha \in S : g(\alpha) \le f(\alpha)\}$ が静止していないと言います。セット $S$ は固定であり、このセットと $T = \{\alpha \in S : f(\alpha) < g(\alpha)\}$ の和集合です。静止していない 2 つの集合の和集合は静止していません。したがって、$T$ は静止しており、$f \in F_{g, T} \subseteq F_g$ であることがわかります。これは各 $f \in F'$ に当てはまります。つまり、$F' \subseteq F_g$、そして$\kappa^+ \le \kappa$です。これは矛盾です。
:::

::: proof
@thm:east-silver を証明します。すべての無限の $\mu < \kappa$ に対して $2^\mu = \mu^+$ の場合、$\kappa$ は制限基数であるため、これらの $\mu$ に対して $2^\mu < \kappa$ になります。したがって、上記の状況にあります。 $X \subseteq \kappa$ の場合、$f_X$ を $\theta$ の関数とします。
$$ f_X(\alpha) = X \cap \kappa_\alpha \in \mathcal{P}(\kappa_\alpha) . $$
$X \ne Y$ にしましょう。 2 つのセットのうちの 1 つに $\xi < \kappa$ が含まれています。 $\xi < \kappa_\beta$にしましょう。次に、すべての $\alpha \ge \beta$ に対して $f_X(\alpha) \ne f_Y(\alpha)$。したがって、関数 $f_X$ は、$2^\kappa$ メンバーとほぼ切り離されたファミリーを形成します。仮説によると、それぞれの $\alpha < \theta$ は $|\mathcal{P}(\kappa_\alpha)| = \kappa_\alpha^+$ になります。 @lem:east-next-values は $2^\kappa \le \kappa^+$ を与えます。
:::

証明には何を使用しましたか? $2^{\kappa_\alpha} = \kappa_\alpha^+$ は、$\alpha < \theta$ の固定セットの場合にのみ必要です。これは、すべての $\mu < \kappa$ に対して $2^\mu < \kappa$ を意味します。したがって、定理はより強力な形式になります。つまり、固定集合 $\alpha$ に対して GCH が $\kappa_\alpha$ で成立する場合、それは $\kappa$ で成立します。 @exr:east-silver-two では、$\kappa$ より下の値を $\kappa_\alpha^{++}$ に変更します。

Fodor の補題には $\theta > \omega$ が必要です。したがって、証明は $\aleph_\omega$ について何も述べていません。

## 可算的共終性

GCH が $\aleph_\omega$ で失敗し、それ以下に維持される可能性はありますか?ここで、特定の大きな基数が一貫している場合、ZFC は答えを決定しません。 3 つの結果を述べます。彼らの証明は本書をはるかに超えています。

- メナヘム・マジドールは超小型カーディナルのモデルからスタートしました。彼は、$\aleph_\omega$ が強力な制限基数であり、$2^{\aleph_\omega} > \aleph_{\omega + 1}$ [@magidor1977] であるモデルを構築しました。したがって、SCH はその中では誤りです。
- 2番目の論文では、彼はさらに大きな枢機卿を使用しました。新しいモデルでは、GCH は $\aleph_\omega$ および $2^{\aleph_\omega} = \aleph_{\omega + 2}$ [@magidor1977a] 以下に当てはまります。したがって、このモデルの $\aleph_\omega$ では、Silver の定理は偽となります。
- サハロン・シェラさんは、ZFC が限界を与えていることを発見しました。 $\aleph_\omega$ が強力な制限基数の場合、$2^{\aleph_\omega} < \aleph_{\omega_4}$ [@shelah1994]。

セクション 10.8 では、マジドールの出発点となった大型枢機卿の名前を挙げています。シェラの定理のインデックス $\omega_4$ は誤植ではありません。これは、$\prod_n \aleph_n$ などの製品の共ファイナリティの可能性に関する彼の理論に由来しており、@exr:east-increasing はその第一歩です。

::: check chk:east-singular
1. $E(\aleph_0) = \aleph_{\omega + 3}$ を唯一の値とします。 $M[G]$ で $2^{\aleph_\omega}$ を検索します。
2. 通常の $\aleph_\alpha$ と $\alpha < \omega_1$ をそれぞれ $E(\aleph_\alpha) = \aleph_{\alpha + 2}$ とします。 $M[G]$ で $2^{\aleph_{\omega_1}}$ を検索します。
3. @lem:east-small-values の証明は、シーケンス $(\kappa_\alpha)$ が連続であることをどこで使用しますか?
4. $\kappa = \aleph_{\omega_1}$ とし、すべての $\alpha < \omega_1$ の $\aleph_{\alpha + 1}$ で、そして私たちが知っている他の場所では GCH が true であるとします。シルバーの定理のより強い形式は適用されますか?
:::
