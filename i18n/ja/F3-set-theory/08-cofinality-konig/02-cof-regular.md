---
title: 正則枢機卿と単数枢機卿
---

@prop:cof-cof-cof により、無限基数 $\kappa$ の共同ファイナリティは最大でも無限基数 $\kappa$ になります。自分たちと同じコファイナリティを持つ枢機卿は、より短いパスでは到達できない枢機卿です。

::: definition def:cof-regular (通常の枢機卿)
無限基数 $\kappa$ は、$\operatorname{cf} \kappa = \kappa$ の場合は **通常の基数** です。
:::

::: lean def:cof-regular
:::

::: definition def:cof-singular (単数枢機卿)
無限基数 $\kappa$ は、$\operatorname{cf} \kappa < \kappa$ の場合、**単数基数**です。
:::

::: lean def:cof-singular
:::

@ex:cof-small のパート 3 には、$\aleph_0$ がレギュラーであると記載されています。 @prop:cof-cof-cof により、$\operatorname{cf} \alpha$ は各制限 $\alpha$ の通常の基数になります。通常の基数では、それぞれの小さなサブセットは有界です。

::: lemma lem:cof-bounded (小さなサブセットは制限されています)
$\kappa$ を無限基数とします。 $|X| < \operatorname{cf} \kappa$ を含む各サブセット $X \subseteq \kappa$ は $\kappa$ で境界付けされます。一部の $\beta < \kappa$ は $X$ の各要素の上にあります。
:::

::: proof
$X$ が cofinal の場合、その注文タイプは少なくとも $\operatorname{cf} \kappa$ になります。次に、$\operatorname{cf} \kappa$ は枢機卿 (@prop:cof-cof-cof) であるため、$|X| \ge \operatorname{cf} \kappa$ になります。したがって、$X$ は cofinal ではなく、一部の $\beta < \kappa$ には $\gamma \in X$ ごとに $\gamma < \beta$ があります。
:::

::: lean lem:cof-bounded
:::

ここからは選択の公理を仮定します。

::: theorem thm:cof-successor-regular (後任枢機卿は常連)
無限基数 $\kappa$ ごとに、後続基数 $\kappa^+$ が正規です。
:::

::: proof
$X \subseteq \kappa^+$ を cofinal とし、$|X| \le \kappa$ とする。順序数の $\kappa^+$ は制限であるため、各 $\beta < \kappa^+$ は $\gamma \in X$ および $\kappa^+ = \bigcup_{\gamma \in X} \gamma$ の下にあります。各 $\gamma \in X$ は $\kappa^+$ の下の順序数であるため、$|\gamma| \le \kappa$ になります。和集合境界 (@thm:crd-union-bound) と @thm:crd-hessenberg は $\kappa^+ \le |X| \cdot \kappa \le \kappa \cdot \kappa = \kappa$ になります。 This is false.したがって、$\kappa^+$ の各 cofinal サブセットのサイズは $\kappa^+$ および $\operatorname{cf} \kappa^+ = \kappa^+$ になります。
:::

::: lean thm:cof-successor-regular
:::

証明では共用体境界の選択を使用します。つまり、各 $\gamma \in X$ から $\kappa$ への注入を選択します。したがって、$\aleph_{\alpha + 1}$ は各順序数 $\alpha$ に対して正規です。制限インデックスの場合、アレフの共終結性はインデックスの共終結性となります。

::: proposition prop:cof-aleph-omega (限界アレフの共終局性)
各制限の順序数は $\alpha$、$\operatorname{cf} \aleph_\alpha = \operatorname{cf} \alpha$。特に $\operatorname{cf} \aleph_\omega = \aleph_0$ と $\aleph_\omega$ は単数形です。
:::

::: proof
極限 $\alpha$ の場合、最初の順序数 $\omega_\alpha$ は、$\omega_\xi$ と $\xi < \alpha$ の上限です。 $X$ を、タイプ $\operatorname{cf} \alpha$ の $\alpha$ の最終サブセットとする。マップ$\xi \mapsto \omega_\xi$は厳密に増加しているため、$\{\omega_\xi : \xi \in X\}$は同じタイプであり、$\omega_\alpha$でcofinalです。ということで$\operatorname{cf} \omega_\alpha \le \operatorname{cf} \alpha$。

逆に、$Y$ を $\operatorname{cf} \omega_\alpha$ 型の $\omega_\alpha$ の共最終サブセットとします。 $y \in Y$ の場合、$h(y)$ を $\alpha$ よりも小さい $y < \omega_\xi$ を持つ最小の $\xi$ とします。 $\xi < \alpha$にしましょう。一部の $y \in Y$ には $y \ge \omega_\xi$ があり、次に $h(y) > \xi$ があります。したがって、$h$ は $\alpha$ の共同最終であり、@lem:cof-any-map は $\operatorname{cf} \alpha \le \operatorname{cf} \omega_\alpha$ になります。
:::

::: lean prop:cof-aleph-omega
:::

したがって、$\aleph_\omega$、$\aleph_{\omega \cdot 2}$、および $\aleph_{\omega^2}$ は、共終性 $\aleph_0$ の単数です。基数 $\aleph_{\omega_1}$ も単数で、共同ファイナリティ $\aleph_1$ です。 @fig:cof-regular-singular は $\aleph_{\omega + 1}$ までの枢機卿をマークします。

::: figure fig:cof-regular-singular {fig=f3-cof-regular-singular width=0.85}
カージナルス $\aleph_0, \aleph_1, \aleph_2, \aleph_3, \dots, \aleph_\omega, \aleph_{\omega+1}$ と共同決勝戦。枢機卿$\aleph_0$と後継枢機卿がレギュラー。中空点 $\aleph_\omega$ は特異であり、共終点 $\aleph_0$ があります。
:::

::: remark rem:cof-weakly-inaccessible (Regular limit cardinals)
$\alpha$ を限界とし、$\aleph_\alpha > \aleph_0$ を正規とする。次に、$\aleph_\alpha = \operatorname{cf} \alpha \le \alpha \le \aleph_\alpha$、つまり $\alpha = \aleph_\alpha$ です。そのような枢機卿は弱くアクセスできません。 ZFC に一貫性がある場合、ZFC は ZFC が存在することを証明しません。ここではこれを証明しません。
:::

::: check chk:cof-regular
1. Is $\aleph_{17}$ regular? $\aleph_{\omega + 5}$ですか？ $\aleph_{\omega^2}$ですか？
2. Find $\operatorname{cf} \aleph_{\omega_1 + \omega}$.
3. @thm:cof-successor-regular の証明では選択公理がどこで使用されますか?
:::
