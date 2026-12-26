---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cum-stages
1. セット $\{\{\emptyset\}\}$ のコードは $2^1 = 2$ であるため、$\{\{\{\emptyset\}\}\}$ のコードは $2^2 = 4$ になります。 $V_3$ のメンバーのコードは $0$ から $3$ であるため、セットは $V_3$ には含まれません。 $V_4$にあり、コードは$0$から$15$です。
2. セットは $\{\{\emptyset\}\}$ と $\{\emptyset, \{\emptyset\}\}$、コードは $2$ と $3$ です。
3. $V_\omega$ の各メンバーはいくつかの $V_n$ 内にあり、$V_n$ のメンバーは有限集合です。セット $V_\omega$ は無限です。また、セット自体がメンバーではありません。
:::

::: answer chk:cum-rank
1. ランクは$2$、$3$、$\omega$です。 2 番目のセットは $\operatorname{rank}(\{\{\emptyset\}\}) = 2$ なので、セットのランクは $\max(0 + 1, 2 + 1) = 3$ になります。
2. $\{\{\{\emptyset\}\}, \{\emptyset\}, \emptyset\}$。
3. $\alpha > 5$ のときは $x \in V_\alpha$ なので、$x$ は $V_6, V_7, \dots$ 内にあり、$\alpha \ge 6$ を含む各 $V_\alpha$ 内にあります。
:::

::: answer chk:cum-epsilon-induction
1. 各 $y \in x$ が何らかのステージにあると仮定し、$\alpha_y$ をそのようなインデックスが最も小さいものとします。置換により、セット $\{\alpha_y : y \in x\}$ が得られ、最高値は $\alpha$ となります。次に、$x \subseteq V_\alpha$、つまり $x \in V_{\alpha + 1}$ です。ステップは交換を使用します。 $\in$ 帰納法を使用すると、@thm:cum-foundation-hierarchy の 2 番目の証明が得られます。
2. いいえ。帰納法により、$n \in \omega$ の場合は $F(n) = n$ になりますが、$F(\omega) = \omega + 1$ の場合は $\operatorname{rank}(\omega) = \omega$ になります。 2 人は、メンバーのランクが最も高いセットと $\emptyset$ について同意します。
:::

::: answer chk:cum-where
1. $\omega + 2$。
2. いいえ。実数のペアのランクは $\omega + 6$ なので、$\mathbb{R} \times \mathbb{R}$ のランクは $\omega + 7$ になります。これは、$V_{\omega + 7}$ のサブセットであり、$V_{\omega + 8}$ のメンバーです。
3. いいえ。セット $\mathcal{P}(\omega)$ のランクは $\omega + 1$ なので、$V_{\omega + 2}$ になりますが、そのパワー セットのランクは $\omega + 2$ です。証明では $\operatorname{rank}(x) + 1 < \lambda$ を使用しますが、これには制限 $\lambda$ が必要です。
:::

::: answer chk:cum-inaccessible
1. $\aleph_\omega$ は、その共終端性が $\omega$ であるため、特異です。 $2^{\aleph_0} \ge \aleph_1$ 以来、$\aleph_1$ は強力な制限ではありません。
2. 両方ともそうです。 $\mathbb{R} \in V_{\omega + 6}$ および $V_{\omega + \omega} \in V_{\omega + \omega + 1}$、両方のステージは $\kappa$ より下です。
3. 規則性は、$\kappa$ 未満の $F$ の値のランクを制限し、制限ステージのサイズを制限します。強力な制限プロパティにより $|V_{\alpha + 1}| = 2^{|V_\alpha|} < \kappa$ が与えられ、それとともに $x \in V_\kappa$ ごとに $|x| < \kappa$ が与えられます。
:::

::: answer chk:cum-reflection
1. 最初ははい: $V_\omega$ は推移的であるため、$x \in V_\omega$ のメンバーは $V_\omega$ にあります。 2 番目は「いいえ」です。文は $V$ では true ですが、$V_\omega$ では false です。 $V_\omega$ の各メンバー $x$ は有限であり、一部の $n \in \omega$ から $x$ への全単射はそれ自体 $V_\omega$ のメンバーであるため、$x$ は $V_\omega$ でも有限です。
2. @prop:cum-zermelo-model による $V_{\omega + \omega}$ では true、$V$ では true。パラメーターがないので、$V_{\omega + \omega}$ に反映されます。
3. 証明には、ZFC のすべてを証明する 1 つの文 $\sigma$ が必要です。 ZFC は、ZFC の各有限部分にモデル $V_\alpha$ があることを、一度に 1 つの有限部分ずつ証明します。 1 つの $V_\alpha$ がすべての公理のモデルであることは証明されません。
:::

## 演習

::: solution exr:cum-list-stages
$V_2 = \{\emptyset, \{\emptyset\}\}$、コードは $0$ および $1$。 $V_3 = \{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}, \{\emptyset, \{\emptyset\}\}\}$、コードは$0$、$1$、$2$、$3$。ツリーは単一のノードです。 1 つの子を持つルート。 1 つの子を持つ 1 つの子を持つルート。ルートには 2 つの子があり、そのうちの 1 つは子を持ちます。 @fig:cum-small-stages がそれらを示しています。
:::

::: solution exr:cum-small-ranks
1. $3$。 2. $\{\emptyset, \{\emptyset\}\}$ のランクは $2$ なので、セットのランクは $3$ になります。 3. $\max(5 + 1, 4 + 1) = 6$。$\{3\}$ のランクは $4$ なので。 4. $\{\omega\}$ と $\omega + 1 = \omega \cup \{\omega\}$ は両方ともランク $\omega + 1$ を持ちます。 5. 各ペア $(m, n)$ は有限ランク $\max(m, n) + 2$ を持ち、これらのランクには制限がないため、$\omega \times \omega$ はランク $\omega$ を持ちます。
:::

::: solution exr:cum-v4-size
$|V_4| = 2^4 = 16$。ちょうど $3$ のランクのメンバーは、$V_3$ には含まれない $V_4$ のメンバーなので、$16 - 4 = 12$ が存在します。 2 つのメンバーを持つ $V_5$ のメンバーは、$V_4$ の異なるメンバーのペアであるため、そのうちの $\binom{16}{2} = 120$ が存在します。
:::

::: solution exr:cum-stage-transitive
$x$ を推移的とし、$z \in y \in \mathcal{P}(x)$ とします。次に、$y \subseteq x$、つまり $z \in x$、つまり $z \subseteq x$、そして $z \in \mathcal{P}(x)$ となります。逆に、$\mathcal{P}(x)$ を推移的とし、$z \in y \in x$ とします。次に、$y \in \{y\} \in \mathcal{P}(x)$、つまり $y \in \mathcal{P}(x)$、つまり $y \subseteq x$、そして $z \in x$ となります。 2 番目の証明では、$\alpha$ で帰納法を使用します。$V_0$ は推移的であり、$V_\alpha$ の場合は $V_{\alpha + 1} = \mathcal{P}(V_\alpha)$ も推移的であり、推移集合の和集合は推移的です。
:::

::: solution exr:cum-rank-powerset
@exr:cum-subset-rank とは、$y \subseteq x$ は $\operatorname{rank}(y) \le \operatorname{rank}(x)$ を意味します。各 $y \in \mathcal{P}(x)$ のランクは最大で $\operatorname{rank}(x)$ であり、$x$ 自体は $\mathcal{P}(x)$ にあります。それでは、@prop:cum-rank-properties、パート 3、$\operatorname{rank}(\mathcal{P}(x)) = \operatorname{rank}(x) + 1$ によるものです。同じ部分は $\operatorname{rank}(\{x\}) = \operatorname{rank}(x) + 1$ になります。 $\bigcup x$ の各メンバーは、いくつかの $y \in x$ のメンバーであるため、$\operatorname{rank}(y) < \operatorname{rank}(x)$ より下のランクになります。したがって、$\operatorname{rank}(\bigcup x) \le \operatorname{rank}(x)$。 $x = \omega$、$\bigcup \omega = \omega$の場合、ランクは同等です。
:::

::: solution exr:cum-subset-rank
@def:cum-rank により、$\operatorname{rank}(x) \le \alpha$ は $x \subseteq V_{\operatorname{rank}(x)} \subseteq V_\alpha$ になります。逆に、$x \subseteq V_\alpha$ の場合、$\alpha$ は定義内の順序数の 1 つであるため、最小のものは最大でも $\alpha$ になります。 $x \subseteq y$なら$x \subseteq y \subseteq V_{\operatorname{rank}(y)}$、つまり$\operatorname{rank}(x) \le \operatorname{rank}(y)$。最後に、$V_\alpha \subseteq V_\alpha$ は $\operatorname{rank}(V_\alpha) \le \alpha$ を与え、@prop:cum-rank-properties (パート 1) によって $\alpha \subseteq V_\alpha$ を与えるので、$\alpha = \operatorname{rank}(\alpha) \le \operatorname{rank}(V_\alpha)$ になります。
:::

::: solution exr:cum-v-omega-countable
@thm:zfc-ackermann のアッカーマン符号化は、$V_\omega$ から $\omega$ への全単射であるため、$V_\omega$ は可算であり、証明では選択の余地なく全単射が定義されます。 2 番目のクレームでは、$\alpha$ で帰納法を使用します。 $\alpha = 0$、$|V_\omega| = \aleph_0 = \beth_0$用。後継品は$|V_{\omega + \alpha + 1}| = 2^{|V_{\omega + \alpha}|} = 2^{\beth_\alpha} = \beth_{\alpha + 1}$。制限 $\lambda$ の場合、$V_{\omega + \lambda}$ は $V_{\omega + \alpha}$ と $\alpha < \lambda$ の結合です。そのサイズは、少なくとも各 $\beth_\alpha$、最大で $|\lambda| \cdot \sup_{\alpha < \lambda} \beth_\alpha = \beth_\lambda$ × @thm:crd-union-bound です。共用体の境界には、共用体のセットごとに全単射を選択するための選択が必要です。順序が正しくないセットに基数を使用する場合も同様です。
:::

::: solution exr:cum-compute-sizes
プログラムは $|V_n| = 0, 1, 2, 4, 16, 65536$ を与えます。 $V_5$ には、$0, 1, 2, 3, 4$ ランクの $1, 1, 2, 12, 65520$ メンバーがいます。ランク $r$ のメンバーは $V_r$ にはない $V_{r+1}$ のメンバーであるため、これらは $r = 0, \dots, 4$ の違い $|V_{r+1}| - |V_r|$ です。
:::

::: solution exr:cum-compute-rank
コード$0$～$20$のランクは$0, 1, 2, 2, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 4, 4, 4, 4, 4$となります。 $40$ にはランク $2$ および $3$ のメンバー $3$ および $5$ があるため、コード $1000$ および $65535$ はランク $4$ を持ち、$2^{40}$ はランク $5$ を持ちます。ランクは、コード $0$ から $7$ のビット長と正確に等しくなります。 $8$ 以降、$t(r)$ から $t(r + 1) - 1$ までのコードのランクは $r$ であり、ビット長よりもはるかにゆっくりと増加します。
:::

::: solution exr:cum-compute-closure
$\operatorname{TC}(4) = 7$、メンバーは$0, 1, 2$。 $\operatorname{TC}(16) = 23$、メンバーは$0, 1, 2, 4$。 $\operatorname{TC}(100) = 103$、メンバーは$0, 1, 2, 5, 6$。 $\operatorname{TC}(1000) = 1007$、メンバーは$0, 1, 2, 3, 5, 6, 7, 8, 9$。 $64$ の下の推移的コードは $0, 1, 3, 7, 11, 15, 23, 31, 39, 47, 55, 63$ です。ノイマン数 $0, 1, 2, 3, 4$ にはコード $0, 1, 3, 11, 2059$ があるため、最初の 4 つがこのリストに含まれます。他のものは順順序数ではない推移的な集合で、コードでは $7 = \{0, 1, \{1\}\}$、つまり $\{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}\}$ となります。
:::

::: solution exr:cum-foundation-converse
各セットが $\mathrm{WF}$ にあり、$x$ を空ではないセットであるとします。 $x$ の各メンバーにはランクがあるため、一部の $y \in x$ のランクが最も低いものもあります。 $z \in x \cap y$ の場合は、@prop:cum-rank-properties による $\operatorname{rank}(z) < \operatorname{rank}(y)$、パート 2。これは、$y$ の選択に反します。したがって、$x \cap y = \emptyset$、そして基礎が成り立ちます。 @prop:cum-rank-propertiesの部品の証明は基礎を使わずにステージのみを使用するため、それなしの$\mathrm{WF}$でも保持されます。
:::

::: solution exr:cum-omega-one
各リレーション $R \subseteq \omega \times \omega$ のランクは最大 $\omega$ なので、$R \in V_{\omega + 1}$、$\omega$ の整次数の集合 $W$ は $V_{\omega + 2}$ になります。それぞれの無限可算順序数 $\beta$ は、ある $R \in W$ の順序タイプであり、ある $R \in W$ の各順序タイプは無限かつ可算です。 $R$ のモストウスキー崩壊は、$\omega_1$ より下のランクのペアのセットである $\beta$ への同型写像であるため、$V_{\omega_1}$ になります。したがって、「$\beta$ は $R$ の注文タイプである」という式は、$V_{\omega_1}$ でも $V$ と同じ意味になります。 $V_{\omega_1}$ に置き換えると、このマップの範囲 $\omega_1 \setminus \omega$ は $V_{\omega_1}$ のメンバーになりますが、この範囲のランクは $\omega_1$ になります。
:::

::: solution exr:cum-inaccessible-model
1. 冪集合: $x \in V_\kappa$ の場合は、$\kappa$ が制限であるため、$\operatorname{rank}(\mathcal{P}(x)) = \operatorname{rank}(x) + 1 < \kappa$ になります。 $V_\kappa$ の $x$ のサブセットはすべて $x$ のサブセットであるため、$V_\kappa$ の $\mathcal{P}(x)$ は同じ意味になります。これは、$\kappa$ が限界順序であることのみを使用します。交換は@thm:cum-inaccessible-modelの証です。強力な制限プロパティを使用して $|x| < \kappa$ を取得し、規則性を使用して値のランクを制限します。
2. $\mu < \kappa$ を枢機卿とします。次に、$V_\kappa$ のべき乗集合公理による $\mu \in V_\kappa$、および $\mathcal{P}(\mu) \in V_\kappa$。これは、$V$ と同じ意味です。 $V_\kappa$ の選択により、$V_\kappa$ では $\mathcal{P}(\mu)$ から順序数 $\beta \in V_\kappa$ への全単射が行われます。続いて$2^\mu = |\beta| \le \beta < \kappa$。
:::

::: solution exr:cum-reflection-one
$\exists y\, \psi(x, y)$ を持つ各 $x$ について、$f(x)$ を証人 $y \in V_\gamma$ を持つ最小の $\gamma$ とし、もう一方の $x$ を $f(x) = 0$ とします。通常の $\delta$ の場合、置き換えによって存在する $g(\delta) = \sup\{f(x) + 1 : x \in V_\delta\} + \delta + 1$ とします。 $\beta_0 = \beta$、$\beta_{m+1} = g(\beta_m)$、$\alpha = \sup_m \beta_m$とします。 $x \in V_\alpha$ の場合、$\varphi(x)$ の場合、証人は $V_\alpha$ にあり、$\psi$ は有界であり、$V_\alpha$ は推移的であるため、$\psi^{V_\alpha}(x, y)$ が成立します。逆に、$\varphi^{V_\alpha}(x)$ は $\psi(x, y)$ で $y \in V_\alpha$ になります。閉じたクラスの場合、$\alpha$ をプロパティの順序数 $\alpha_i$ の制限とします。各 $x \in V_\alpha$ はいくつかの $V_{\alpha_i}$ に存在するため、証人は $V_{\alpha_i} \subseteq V_\alpha$ に存在します。
:::

::: solution exr:cum-zermelo-paper
ゼルメロの境界数は彼の公理のモデルの高さであり、定義可能なものだけでなく、モデルのすべてのサブクラスを置き換えて読み取られます。 ureElement がない場合、そのようなモデルはステージ $V_\kappa$ です。 ZFC では、$V_\kappa$ がこの二次的な意味での ZFC のモデルである場合、基軸 $\kappa$ は正確にアクセスできません。これがツェルメロの圏定理です。 @thm:cum-inaccessible-model は、一次公理の場合、$\kappa$ からモデルへの方向です。 ureelements は最下段のみ変更します。ureelements のセット $U$ にわたる階層は、$\emptyset$ の代わりに $U$ で始まります。
:::

::: solution exr:cum-levy-paper
この文書の原則では、@thm:cum-reflection 以上のものを求めています。私たちのものは、$\alpha$ を持つステージ $V_\alpha$ に極限順序数を与えます。これは ZF の定理です。アクセス不可能な $\alpha$ などの追加のプロパティを持つリフレクション ステージ $V_\alpha$ を要求する原則は、このプロパティを持つ順序数が存在することを証明します。アクセスできない基数が存在することが証明された場合、ZFC が矛盾しない限り、セクション 10.5 までに、それは ZFC の定理ではありません。このような原理は新しい公理であり、論文のタイトルにあるように強い無限の公理です。
:::
