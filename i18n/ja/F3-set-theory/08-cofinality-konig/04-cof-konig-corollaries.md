---
title: ケーニッヒの定理の帰結
---

単数基数は、そのサイズよりも少ない部分の結合であり、各部分は全体よりも小さくなります。ケーニッヒの定理は、これをべき乗の不等式に変えます。 @fig:cof-konig-pieces は $\aleph_\omega$ のピースを示します。

::: figure fig:cof-konig-pieces {fig=f3-cof-konig-pieces width=0.75}
$n < \omega$ のピース $A_n = \omega_n$ の和集合としての枢機卿 $\aleph_\omega$。 $\omega$ のピースがあり、各ピースのサイズは $\aleph_n < \aleph_\omega$ です。幅はピースの順序のみを示しており、サイズではありません。
:::

::: theorem thm:cof-power-cof (枢機卿はその共同ファイナリティに対してその力よりも弱い)
無限基数 $\kappa$、$\kappa < \kappa^{\operatorname{cf} \kappa}$ ごとに。
:::

::: proof
$\theta = \operatorname{cf} \kappa$ とし、$f : \theta \to \kappa$ を共同最終とします。順序数の $\kappa$ は制限であるため、各 $\beta < \kappa$ は $f(\xi)$ および $\kappa = \bigcup_{\xi < \theta} f(\xi)$ の下にあります。各 $\beta < \kappa$ を $(\xi, \beta)$ のペアに送信します。ここで、$\xi$ は、$\beta < f(\xi)$ の最小インデックスです。これは、セット $f(\xi)$ の素結合への $\kappa$ の注入です。それで
$$\kappa \le \sum_{\xi < \theta} |f(\xi)| < \prod_{\xi < \theta} \kappa = \kappa^\theta.$$
厳密な不等式は、各 $\xi$ の $|f(\xi)| < \kappa$ であるため、ケーニッヒの定理です。
:::

::: lean thm:cof-power-cof
:::

通常の $\kappa$ の場合、定理は $\kappa < \kappa^\kappa = 2^\kappa$ となります。これはカントールの定理です。単数形の $\kappa$ の場合は、新しいものになります。たとえば、$\aleph_\omega < \aleph_\omega^{\aleph_0}$ です。

::: corollary cor:cof-cof-power (権力の共同終結性)
$\kappa$ を無限基数とし、$\lambda \ge 2$ とします。次に$\operatorname{cf} \lambda^\kappa > \kappa$。特に$\operatorname{cf} 2^\kappa > \kappa$。
:::

::: proof
$\mu = \lambda^\kappa$ にしましょう。すると、$\mu \ge 2^\kappa > \kappa$なので、$\mu$は無限大となります。 $\operatorname{cf} \mu \le \kappa$ だとします。次に、@thm:cof-power-cof、@prop:crd-power-laws、および @thm:crd-hessenberg は次のようになります。
$$\mu < \mu^{\operatorname{cf} \mu} \le \mu^\kappa = (\lambda^\kappa)^\kappa = \lambda^{\kappa \cdot \kappa} = \lambda^\kappa = \mu.$$
これは誤りなので、$\operatorname{cf} \mu > \kappa$ です。
:::

::: lean cor:cof-cof-power
:::

::: corollary cor:cof-continuum-not-aleph-omega (連続体はアレフ・オメガではない)
$2^{\aleph_0} \ne \aleph_\omega$。
:::

::: proof
@cor:cof-cof-power、$\operatorname{cf} 2^{\aleph_0} > \aleph_0$ による。 @prop:cof-aleph-omega、$\operatorname{cf} \aleph_\omega = \aleph_0$ による。
:::

::: lean cor:cof-continuum-not-aleph-omega
:::

同じ証明は、$\omega \cdot 2$ や $\omega^2$ (@exr:cof-continuum-values) など、共ファイナリティ $\omega$ の制限 $\alpha$ について、$2^{\aleph_0}$ が $\aleph_\alpha$ ではないことを示しています。カントールの定理により、$\aleph_0$ は除外されます。セクション 8.5 では、ZFC は他のアレフを排除しないと述べています。

::: check chk:cof-corollaries
1. $2^{\aleph_1} \ne \aleph_{\omega_1}$ を表示します。
2. ケーニッヒの定理は $2^{\aleph_0} = \aleph_{\omega_1}$ を除外しますか?
3. $\aleph_\omega < \aleph_\omega^{\aleph_0}$ となるのはどれですか?
:::
