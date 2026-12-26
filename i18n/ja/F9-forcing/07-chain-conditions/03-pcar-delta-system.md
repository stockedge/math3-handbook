---
title: 一般的な Δ システムの補題
---

アンチチェーンが小さいことをどうやって示すのでしょうか?第 6 章では、有限条件の不可算族を取り上げ、ドメインが Δ システム (@def:cnch-delta-system) を形成する不可算サブファミリーを見つけました。それらのいずれか 2 つが同じルート $R$ で満たされます。 $R$ で一致する 2 つの条件は互換性があります。一部の無限基数 $\kappa$ に対して、条件のサイズは $\kappa$ より小さくなります。この方法が有効であるためには、家族の人数がどれくらいでなければならないでしょうか?

これは、小さなセットの *小さい* サブセットの数と比較して大きくなければなりません。基数 $\lambda \ge 2$ と無限基数 $\kappa$ の場合、
$$ \lambda^{<\kappa} = \sup \{\lambda^\mu : \mu < \kappa \text{ is a cardinal}\} . $$ {#eq:pcar-weak-power}
たとえば、$\lambda$ が無限の場合は $\lambda^{<\omega} = \lambda$、$\lambda^{<\omega_1} = \lambda^{\aleph_0}$ です。各 $\mu < \kappa$ の $2^\mu > \mu$ なので、常に $\lambda^{<\kappa} \ge \kappa$ になります。

::: theorem thm:pcar-delta-system (Δ系補題、一般形式)
$\kappa$ を無限基数とし、$\theta > \kappa$ を各 $\alpha < \theta$ の $|\alpha|^{<\kappa} < \theta$ などの通常の基数とします。 $(A_i)_{i \in I}$ を、各 $i \in I$ の $|I| = \theta$ および $|A_i| < \kappa$ を含むセットのファミリーとする。次に、$(A_i)_{i \in J}$ がΔシステムとなるような $J \subseteq I$ と $|J| = \theta$ のセットがあります。
:::

$\kappa = \omega$ の場合、条件は $|\alpha|^{<\omega} < \theta$ となります。これは、数えられない通常の $\theta$ ごとに当てはまります。したがって、@lem:cnch-delta-system は $\kappa = \omega$、$\theta = \omega_1$ の場合です。

証明の考え方は、すべてを $\theta$ 線上に移動することです。次に、@fig:pcar-delta-system のように、各セット $A_\delta$ には、$\delta$ の下の部分と $\delta$ 以降の部分があります。 Fodor の補題は、下位部分を 1 つの固定順序数 $\gamma$ 未満に保ちます。 $\gamma$ には小さなサブセットがほとんどないため、多くの下位部分は同等です。上部のパーツを次々と切り離していきます。最初に読むときは証明をスキップして、@cor:pcar-fn に進むことができます。

::: figure fig:pcar-delta-system {fig=f9-pcar-delta-system width=0.95}
$\theta$ 行にある証拠。各行は、固定集合 $S$ の点 $\delta$ に対する集合 $A_\delta$ です。 $\delta$ の下の $A_\delta$ の部分は $\gamma$ の下にあり、各行で同じセットの $R$ です。次の $\delta'$ は、$A_\delta$ のすべての要素の上に取得されます。したがって、上部には共通点がありません。
:::

::: proof
集合 $I$ は、集合 $I_\mu = \{i \in I : |A_i| = \mu\}$ と基数 $\mu < \kappa$ の和集合です。これらは最大でも $\kappa < \theta$ セットであり、$\theta$ が通常です。したがって、一部の $I_\mu$ のサイズは $\theta$ です。他のインデックスを削除し、残りの名前を変更します。同じサイズ $\mu < \kappa$ のセットのファミリー $(A_\delta)_{\delta < \theta}$ があります。すべての $A_\delta$ の和集合には、最大でも $\theta \cdot \kappa = \theta$ 要素 (@thm:crd-union-bound) が含まれます。したがって、各 $\delta$ に対して $A_\delta \subseteq \theta$ であると仮定することもできます。

*定常集合* $\mu$ が無限の場合は $\nu = \mu^+$ とし、$\mu$ が有限の場合は $\nu = \omega$ とします。次に、$\nu$ は $\mu < \nu \le \kappa < \theta$ の通常の枢機卿です。させて
$$ S = \{\delta < \theta : \operatorname{cf} \delta = \nu\} . $$
$S$ は $\theta$ で固定です。 $C$ をクラブとし、$c: \theta \to C$ をその増加する列挙とします。この場合、$c(\nu) \in C$ は増加シーケンス $(c(\xi))_{\xi < \nu}$ の上限であるため、その共終点は $\operatorname{cf} \nu = \nu$ になります。

*下部の境界* $\delta \in S$ とします。セット $A_\delta \cap \delta$ には最大でも $\mu < \operatorname{cf} \delta$ 要素があります。したがって、$\delta$ では cofinal ではなく、上限 $f(\delta) < \delta$ があります。 @thm:club-fodor によって、$f$ が定数値を持つ定常集合 $S' \subseteq S$ が存在します。したがって、一部の無限 $\gamma < \theta$ については、すべての $\delta \in S'$ に対して $A_\delta \cap \delta \subseteq \gamma$ が得られます。

*ルート。* 最大 $\mu$ 要素を持つ $\gamma$ の空でないサブセットは、$\mu$ から $\gamma$ までの関数の範囲です。したがって、$\gamma$ には、このサイズの $|\gamma|^\mu + 1$ サブセットが最大でも含まれます。この数値は、$\theta$ の条件により $\theta$ よりも小さくなります。固定セット $S'$ のサイズは $\theta$ です。 $\theta$はレギュラーなので、$\delta \in S''$は全て$A_\delta \cap \delta = R$とサイズ$\theta$のセット$R \subseteq \gamma$とセット$S'' \subseteq S'$があります。

*上部。* 各 $A_\delta$ には $\theta$ よりも要素が少ないため、$\theta$ で囲まれます。 $\xi < \theta$ の再帰によって $\delta_\xi \in S''$ を選択します。$\delta_\xi$ を、すべての $\eta < \xi$ について、すべての $\delta_\eta$ よりも大きく、$A_{\delta_\eta}$ のすべての要素よりも大きい $S''$ の最小要素とします。 $\theta$ の $\theta$ 未満の限定されたサブセットの結合が限定されているため、これは存在します。 $J = \{\delta_\xi : \xi < \theta\}$にしましょう。 $\eta < \xi$の場合は$A_{\delta_\eta} \subseteq \delta_\xi$があります。したがって
$$ A_{\delta_\eta} \cap A_{\delta_\xi} = A_{\delta_\eta} \cap (A_{\delta_\xi} \cap \delta_\xi) = A_{\delta_\eta} \cap R = R . $$
したがって、$(A_\delta)_{\delta \in J}$ は、ルート $R$ を持つΔシステムです。
:::

条件 $|\alpha|^{<\kappa} < \theta$ は、可能なルートの数の 1 か所でのみ使用されます。 $\theta$ の規則性はあらゆるところで使用されます。基数 $\kappa$ は単数でも構いません。

::: example ex:pcar-theta (どの θ が十分に大きいでしょうか?)
集合 $A_i$ が可算であるとすると、$\kappa = \omega_1$ となります。補題には、すべての $\alpha < \theta$ に対して $|\alpha|^{\aleph_0} < \theta$ が必要です。 $\theta = \omega_2$ の場合、これは $\aleph_1^{\aleph_0} < \aleph_2$ となります。$\aleph_1^{\aleph_0} = 2^{\aleph_0}$ 以降、CH が true の場合にのみ true になります。 CH がなければ、$\theta = (2^{\aleph_0})^+$ を取ることができます。一般に、次の証明が示すように、$\kappa$ が通常で $\lambda \ge 2$ の場合は、$\theta = (\lambda^{<\kappa})^+$ が適切な選択です。

GCH では、通常の $\theta > \kappa$ をそれぞれ十分な大きさにできません。 $\kappa = \omega_1$ と $\theta = \omega_{\omega + 1}$ とします。 @thm:cof-konig によって、$\aleph_\omega^{\aleph_0} > \aleph_\omega$ になります。したがって、$\alpha = \omega_\omega$ はこの条件の反例になります。
:::

## サイズがκ未満の部分関数

::: corollary cor:pcar-fn (The chain condition of Fn(I, J, κ))
$\kappa$ を無限基数とし、$I$ および $J$ を $|J| \ge 2$ で設定します。次に、$\operatorname{Fn}(I, J, \kappa)$ には $(|J|^{<\kappa})^+$-cc があります。
:::

::: proof
$\lambda = |J|^{<\kappa}$ と $\theta = \lambda^+$ とします。次に、$\theta$ が通常で、$\theta > \lambda \ge \kappa$ です。

*$\kappa$ を通常とします。* 最初に $\lambda^{<\kappa} = \lambda$ を示します。 $\kappa$ 以下の順序数から $J$ までのすべての関数の集合 $H$ のサイズは $\kappa \cdot \lambda = \lambda$ です。 $\mu < \kappa$ を枢機卿とし、$h: \mu \to H$ とします。 $\kappa$ は正規であるため、関数 $h(\xi)$ の長さは制限された $\beta < \kappa$ になります。固定の $\beta$ の場合、そのような $h$ は、$\beta$ から $J$ の一部の $\mu$ 関数によって与えられます。したがって、それらは最大でも $(|J| + 1)^{|\beta| \cdot \mu} \le \lambda$ 個あります (有限 $|J|$ の場合、無限の $\rho$ ごとに $(|J| + 1)^\rho = 2^\rho$ になることに注意してください)。 $\kappa$ $\beta$ の選択肢がございます。ということで$\lambda^\mu = |H|^\mu \le \kappa \cdot \lambda = \lambda$。

それぞれの $\alpha < \theta$ には $|\alpha| \le \lambda$ があるため、$|\alpha|^{<\kappa} \le \lambda < \theta$ になります。 @thm:pcar-delta-systemを使用できます。 $(p_i)_{i < \theta}$ を条件のファミリとします。サイズ $\theta$ のセット $K \subseteq \theta$ があり、ドメイン $\operatorname{dom}(p_i)$ と $i \in K$ がルート $R$ を持つ Δ システムを形成します。こちらは$|R| < \kappa$。最大で $R$ から $J$ までの $|J|^{|R|} \le \lambda < \theta$ 関数があります。つまり、$p_i \restriction R = p_j \restriction R$を含む$K$には$i \ne j$があります。この場合、$p_i \cup p_j$ は $\kappa$ よりも要素が少ない関数です。 $p_i$と$p_j$の共通拡張子です。したがって、サイズ $\theta$ のアンチチェーンはありません。

*$\kappa$ を単数とします。* $(p_i)_{i < \theta}$ を条件のファミリとします。 $\theta > \kappa$ は正規なので、$\theta$ 多くの $i$ に対して $|p_i| \le \mu$ というような無限基数 $\mu < \kappa$ が存在します。この$p_i$は$\operatorname{Fn}(I, J, \mu^+)$の条件であり、$\mu^+ < \kappa$が通常です。最初のケースでは、このポーズセットには $(|J|^\mu)^+$-cc および $(|J|^\mu)^+ \le \theta$ があります。つまり、$p_i$のうちの2つは互換性があります。
:::

常時3つのケースを使用しています。

- $\operatorname{Fn}(I, J)$ と $2 \le |J| \le \aleph_0$: ここでは $|J|^{<\omega} = \aleph_0$、そして再び ccc を取得します。
- $\operatorname{Fn}(I, 2, \omega_1)$: ここでは $2^{<\omega_1} = 2^{\aleph_0}$ なので、ポセットには $(2^{\aleph_0})^+$-cc があります。 CH の下では、$\omega_2$-cc です。セット$I$は任意のサイズにすることができます。
- $\operatorname{Fn}(I, J, \kappa)$ と $|J| = \lambda \ge \kappa$: ポセットには $(\lambda^{<\kappa})^+$-cc があります。

これは可能な限り最良の限界に近い値です。 $|I| \ge \kappa$ にしましょう。各 $\mu < \kappa$ について、サイズ $\mu$ の固定ドメインを持つ関数は、サイズ $|J|^\mu$ のアンチチェーンを形成します。

::: check chk:pcar-delta-system
1. ペアごとに素な集合のΔ系の根は何ですか?すべてのセット $A_\delta$ が等しい場合、証明は何を行うのでしょうか?
2. 証明では、なぜ共終性 $\omega$ ではなく、共終性 $\mu^+$ のポイント $\delta$ を使用するのですか?
3. GCH を想定します。 @cor:pcar-fn はどの $\theta$ に対して $\operatorname{Fn}(\omega_7, 2, \omega_3)$ の $\theta$-cc を与えますか?
4. $(A_\alpha)_{\alpha < \omega_1}$ ファミリと $A_\alpha = \alpha$ は、可算セットで構成されます。 Δ系という数え切れないほどのサブファミリーがあるのでしょうか？
:::
