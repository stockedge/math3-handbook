---
title: 一般化連続体仮説の下での検出力
---

$\mathsf{GCH}$ では、無限基数の各べき乗 $\kappa^\lambda$ は、$\kappa$ の共終性によって決定される値を持ちます。まず、小さな枢機卿の力では及ばない枢機卿の名前を挙げます。

::: definition def:cof-strong-limit (強力な制限基数)
無限基数 $\kappa$ は、各基数 $\lambda < \kappa$ に対する $2^\lambda < \kappa$ の場合の **強い制限基数** です。
:::

::: lean def:cof-strong-limit
:::

$2^n$ は各 $n$ に対して有限であるため、基数 $\aleph_0$ は強力な制限です。ベス番号 $\beth_\omega$ は強力な制限 (@def:crd-beth) です。各 $\lambda < \beth_\omega$ は $\beth_n$ よりも下にあり、次に $2^\lambda \le 2^{\beth_n} = \beth_{n + 1} < \beth_\omega$ よりも下にあります。 $2^\lambda \ge \lambda^+$ 以降、強力な制限は制限基数です。 $\mathsf{GCH}$、$2^\lambda = \lambda^+$ の下では、各制限基数は強力な制限になります。

::: proposition prop:cof-gch-powers (GCH の下での権限)
$\mathsf{GCH}$ と仮定します。 $\kappa$ と $\lambda$ を無限基数とします。

1. $\kappa \le \lambda$の場合は$\kappa^\lambda = \lambda^+$。
2. $\operatorname{cf} \kappa \le \lambda < \kappa$の場合は$\kappa^\lambda = \kappa^+$。
3. $\lambda < \operatorname{cf} \kappa$の場合は$\kappa^\lambda = \kappa$。
:::

::: proof
1. $2^\lambda \le \kappa^\lambda \le (2^\kappa)^\lambda = 2^{\kappa \cdot \lambda} = 2^\lambda$、および$2^\lambda = \lambda^+$。
2. @thm:cof-power-cof およびパート 1、$\kappa < \kappa^{\operatorname{cf} \kappa} \le \kappa^\lambda \le \kappa^\kappa = \kappa^+$ による。
3. ここは$\lambda < \kappa$。各関数 $f : \lambda \to \kappa$ のサイズ範囲は最大 $\lambda < \operatorname{cf} \kappa$ です。 @lem:cof-bounded では、範囲は $\alpha < \kappa$ の範囲内にあります。したがって、$\lambda$ から $\kappa$ までの関数のセットは、$\lambda$ から $\alpha$ までの関数のセットを $\alpha < \kappa$ で結合したものになります。 $\alpha < \kappa$ の場合、$\kappa$ の下の無限基数である $\mu = \max(|\alpha|, \lambda)$ とします。次に$|\alpha|^\lambda \le \mu^\mu = 2^\mu = \mu^+ \le \kappa$。結合境界により、$\kappa^\lambda \le \kappa \cdot \kappa = \kappa$ および $\kappa \le \kappa^\lambda$ が得られます。
:::

::: lean prop:cof-gch-powers
:::

@fig:cof-gch-table には 5 人の枢機卿の権限がリストされています。パート 2 が適用される行があるのは、単数形の $\aleph_\omega$ のみです。

::: figure fig:cof-gch-table {fig=f3-cof-gch-table width=0.7}
$\mathsf{GCH}$ の下に $\kappa^\lambda$ を乗算し、行に $\kappa$、列に $\lambda$ を配置します。対角線上、$\kappa^\lambda = \lambda^+$。対角線の下の $\kappa^\lambda = \kappa$。ただし、$\aleph_\omega$ 行の網掛けのセルは $\operatorname{cf} \aleph_\omega \le \lambda$ と $\kappa^\lambda = \aleph_{\omega + 1}$ です。
:::

$\mathsf{GCH}$ がなければ、後継者アレフの権限は依然として小さな権限に低下します。これがハウスドルフの公式です。

::: theorem thm:cof-hausdorff (ハウスドルフの公式)
すべての順序数 $\alpha$ および $\beta$ について、
$$\aleph_{\alpha + 1}^{\aleph_\beta} = \aleph_{\alpha + 1} \cdot \aleph_\alpha^{\aleph_\beta}.$$
:::

::: proof
両方の因数が最大でも $\aleph_{\alpha + 1}^{\aleph_\beta}$ であり、無限基数の積がそれらの最大値 (@prop:crd-max) であるため、右側は最大でも左側です。逆の場合は 2 つのケースがあります。

$\beta \ge \alpha + 1$の場合は$2 \le \aleph_\alpha < \aleph_{\alpha + 1} \le 2^{\aleph_\beta}$。つまり、$\aleph_{\alpha + 1}^{\aleph_\beta} \le (2^{\aleph_\beta})^{\aleph_\beta} = 2^{\aleph_\beta} \le \aleph_\alpha^{\aleph_\beta}$。

$\beta \le \alpha$ の場合は、$\aleph_\beta < \aleph_{\alpha + 1} = \operatorname{cf} \aleph_{\alpha + 1}$、@thm:cof-successor-regular になります。 @prop:cof-gch-powers のパート 3 と同様に、$\omega_\beta$ から $\omega_{\alpha + 1}$ までの各関数には、$\gamma < \omega_{\alpha + 1}$ および $|\gamma| \le \aleph_\alpha$ の範囲があります。結合境界は $\aleph_{\alpha + 1}^{\aleph_\beta} \le \aleph_{\alpha + 1} \cdot \aleph_\alpha^{\aleph_\beta}$ になります。
:::

::: lean thm:cof-hausdorff
:::

たとえば、$\aleph_1^{\aleph_0} = \aleph_1 \cdot \aleph_0^{\aleph_0} = \aleph_1 \cdot 2^{\aleph_0} = 2^{\aleph_0}$。帰納法により、$n < \omega$ (@exr:cof-hausdorff-powers) ごとに $\aleph_n^{\aleph_0} = \aleph_n \cdot 2^{\aleph_0}$ になります。

::: check chk:cof-gch
1. $\mathsf{GCH}$ で、$\aleph_\omega^{\aleph_0}$、$\aleph_\omega^{\aleph_\omega}$、$\aleph_1^{\aleph_0}$、および $\aleph_{\omega_1}^{\aleph_0}$ を見つけます。
2. $\aleph_1$は強力な制限枢機卿ですか？
3. ハウスドルフの公式を使用して、$\aleph_2^{\aleph_0} = \aleph_2 \cdot 2^{\aleph_0}$ を示します。
:::
