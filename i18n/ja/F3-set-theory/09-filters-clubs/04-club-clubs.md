---
title: 閉じた無制限のセット
---

$\omega$ では、有限集合は自然な大集合です。 $\omega_1$ には、より自然な候補があります。 $\omega_1$ の可算サブセットは @prop:wo-sup と @prop:cho-countable-union によって境界付けられるため、可算補数を持つセットは各末尾を含むフィルターを形成します。ただし、$\omega_1$ の順序により、さらに細かい概念が得られます。それがこの章の残りの部分の主題です。このセクションと次の 3 つのセクションでは、$\kappa$ は通常の不可算基数 (@def:cof-regular) であり、$\kappa = \omega_1$ を思い浮かべるかもしれません。各後続枢機卿は @thm:cof-successor-regular によって正規であるため、$\omega_1$ および $\omega_2$ が例になります。

::: definition def:club-club (クラブ)
$C \subseteq \kappa$ にしましょう。 $C$ のセットは、$\sup(C \cap \alpha) = \alpha$ の各極​​限順序数 $\alpha < \kappa$ の $\alpha \in C$ の場合、$\kappa$ で *閉じられます*。各 $\beta < \kappa$ に $\gamma \ge \beta$ を含む $\gamma \in C$ がある場合、$\kappa$ では *無制限* になります。 $\kappa$ の **クラブ** は、$\kappa$ の閉じた無制限のサブセットです。
:::

::: lean def:club-club
:::

セット $C$ は、$\sup X < \kappa$ を持つ空ではない $X \subseteq C$ ごとに $\sup X \in C$ の場合にのみ閉じられます。 $X$ に最大の要素がある場合、$\sup X$ がその要素です。そうでない場合、$\alpha = \sup X$ は極限順序数であり、$\sup (C \cap \alpha) = \alpha$ です。したがって、$C$ の点の各増加シーケンスの制限は、$\kappa$ より小さい場合、$C$ になります。 @fig:club-club は $\omega_1$ のクラブを示します。

::: figure fig:club-club {fig=f3-club-club width=0.9}
$\omega_1$ にあるクラブ。$\omega_1$ に向かうライン上に描かれます。クラブの色の増加する各ポイントのシーケンスは、クラブ内の塗りつぶされたリングにその最高点があります。後続順順序数は、中空のドットとして、閉じられていない無制限のセットを形成します。
:::

*$\omega_1$ の例。セット $\omega_1$ はクラブであり、各テール $\{\alpha : \beta < \alpha < \omega_1\}$ も同様です。可算極限順順序数はクラブを形成します。極限順順序数の上限は極限順順序数であり、$\beta + \omega$ は $\beta$ を超える極限順序です。後続順序数は、閉じられていない無制限のセットを形成します。$\omega$ は、その下にある後続順序数の上限です。可算集合は有界であるため、クラブではありません。セット $\omega + 1 = \{0, 1, \dots, \omega\}$ は閉じていますが、有界です。

次の定理が主要なツールです。 $\operatorname{cf} \kappa > \omega$ が必要です。これが、$\kappa$ を正規かつ数えられないものとする理由です。

::: theorem thm:club-club-filter (クラブフィルター)
$\kappa$ を通常の不可算基数とします。

1. $\kappa$ 内の $\kappa$ 未満のクラブの交差点がクラブです。
2. クラブを含むセット $A \subseteq \kappa$ は、$\kappa$ 上のフィルター (*クラブ フィルター*) を形成します。これには、そのメンバーの $\kappa$ 未満の各ファミリーの共通部分が含まれており、有界セットは含まれていません。
:::

::: proof
*パート 1.* $\lambda < \kappa$ とし、$C_\xi$ を各 $\xi < \lambda$ のクラブとし、交差点 $C$ を持ちます。 $\sup(C \cap \alpha) = \alpha$で$\alpha < \kappa$を制限とします。それぞれ $\xi$、$C_\xi \cap \alpha \supseteq C \cap \alpha$、つまり $\sup (C_\xi \cap \alpha) = \alpha$ および $\alpha \in C_\xi$ です。ということで$C$は閉店です。

バウンドの場合は、$\beta < \kappa$ とします。 $\kappa$ の下に $\beta_0 < \beta_1 < \dots$ を構築します。 $\beta_0 = \beta$にしましょう。 $\beta_n$ が与えられた場合、各 $\xi < \lambda$ について、$\gamma_{n, \xi}$ を $\beta_n$ より上の $C_\xi$ の最小要素とし、$\beta_{n+1} = \sup_{\xi < \lambda} (\gamma_{n, \xi} + 1)$ とします。これは、$\kappa$ より下の $\lambda < \kappa$ 順序数の上限であるため、$\kappa$ が正規であるため、$\beta_{n+1} < \kappa$ になります。 $\alpha = \sup_n \beta_n$にしましょう。次に、$\operatorname{cf} \kappa > \omega$ なので $\alpha < \kappa$、$\alpha$ は極限順序数です。各 $\xi$ について、$C_\xi$ のポイント $\gamma_{n, \xi}$ は $\beta_n < \gamma_{n, \xi} < \beta_{n+1} < \alpha$ を満たします。つまり、$\sup (C_\xi \cap \alpha) = \alpha$、および$\alpha \in C_\xi$です。したがって、$\alpha \in C$と$\alpha > \beta$です。

*その 2.* セット $\kappa$ はクラブです。クラブには境界がなく空ではないため、空のセットにはクラブが含まれません。クラブを含むセットのスーパーセットには、クラブも含まれます。 $\xi < \lambda < \kappa$ の $A_\xi \supseteq C_\xi$ の場合、パート 1 により、$\bigcap_\xi A_\xi$ にはクラブ $\bigcap_\xi C_\xi$ が含まれます。有界セットには非有界セットが含まれないため、クラブは含まれません。
:::

::: lean thm:club-club-filter
:::

$\kappa = \omega_1$ の場合、クラブ フィルターは可算交差の下で閉じており、可算セットは含まれません。セクション 9.7 は、これが限外濾過装置ではないことを示しています。通常の機能では多くのクラブが提供されます。第 4 章では、すべての順序数 (@def:tfr-normal) について定義しました。ここで、関数 $f : \kappa \to \kappa$ は、厳密に増加している場合は *正常* であり、各制限 $\alpha < \kappa$ については $f(\alpha) = \sup_{\beta < \alpha} f(\beta)$ です。第 4 章と同様に、$\beta$ (@lem:wo-increasing) ごとに $f(\beta) \ge \beta$。

::: proposition prop:club-fixed-points (通常の行事からのクラブ)
$\kappa$ を通常の不可算基数とし、$f : \kappa \to \kappa$ を通常の基数とします。すると、$f$の範囲と$f$の固定点の集合$\{\alpha < \kappa : f(\alpha) = \alpha\}$が$\kappa$のクラブになります。
:::

::: proof
*範囲。* $f(\beta) \ge \beta$ 以降、制限はありません。 $\alpha < \kappa$ を $\sup(\operatorname{ran} f \cap \alpha) = \alpha$ での制限とします。集合 $\{\beta : f(\beta) < \alpha\}$ は $\kappa$ の初期セグメントであるため、順序数の $\delta$、および $0 < \delta \le \alpha$ になります。 $\delta = \gamma + 1$ の場合、$f(\gamma)$ は $\operatorname{ran} f \cap \alpha$ の最大の要素であり、最高値は $f(\gamma) < \alpha$ です。つまり、$\delta$が限界で、$f(\delta) = \sup_{\beta < \delta} f(\beta) = \sup(\operatorname{ran} f \cap \alpha) = \alpha$になります。

*固定点。* $\alpha < \kappa$ を $\sup(D \cap \alpha) = \alpha$ の極限とする。ここで、$D$ は固定点のセットです。次に、$f$ が増加しており、$D \cap \alpha$ が $\alpha$ の共同最終であるため、$f(\alpha) = \sup_{\beta < \alpha} f(\beta) = \sup_{\beta \in D \cap \alpha} f(\beta) = \sup (D \cap \alpha) = \alpha$ になります。ということで$D$は閉店です。境界については、$\beta < \kappa$ とし、$\beta_0 = \beta + 1$ および $\beta_{n+1} = f(\beta_n)$ とします。順序は減らず、$\operatorname{cf} \kappa > \omega$から$\alpha = \sup_n \beta_n < \kappa$になります。 $n$ 以降のシーケンスが一定である場合、$\alpha = \beta_n$ は固定小数点です。それ以外の場合は、$\alpha$ が限界で、$f(\alpha) = \sup_n f(\beta_n) = \sup_n \beta_{n+1} = \alpha$ になります。どちらの場合も $\alpha > \beta$ です。
:::

::: lean prop:club-fixed-points
:::

後半は$\kappa$の中の@thm:tfr-fixed-point。例えば、@prop:oar-exp-lawsでは$\alpha \mapsto \omega^\alpha$が正常で、$\omega_1$は$\omega_1$に送信されます。したがって、$\omega_1$ より下のイプシロン番号は、$\omega_1$ のクラブを形成します。マップ $\alpha \mapsto \omega \cdot \alpha$ も正常で、その範囲は可算極限順序数と合わせて $0$ です。

::: check chk:club-clubs
1. $\omega_1$ のクラブは次のセットのうちどれですか? (a) $\{\omega \cdot \alpha : \alpha < \omega_1\}$。 (b) $\{\alpha + 1 : \alpha < \omega_1\}$。 (c) $\{\alpha : \omega^2 < \alpha < \omega_1\}$。 (d) $\alpha$ が極限順順序数の極限となるような可算 $\alpha$ のセット。
2. $\omega_1$ の可算サブセットが制限されているのはなぜですか?
3. @thm:club-club-filter の証明では、$\kappa$ が正規であるという事実がどこで使用され、どこで $\operatorname{cf} \kappa > \omega$ が使用されますか?
:::
