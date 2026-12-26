---
title: 連続体仮説
---

F1は連続体仮説を言葉で述べた(@rem:card-continuum-hypothesis)。アレフでは、それとその一般的な形式を方程式として書きます。

::: definition def:cof-ch (連続体仮説)
**連続体仮説**、$\mathsf{CH}$ はステートメント $2^{\aleph_0} = \aleph_1$ です。
:::

::: lean def:cof-ch
:::

::: definition def:cof-gch (一般化された連続体仮説)
**一般化連続体仮説**、$\mathsf{GCH}$ は、無限基数 $\kappa$ ごとに $2^\kappa = \kappa^+$ であるというステートメントです。同等の、各順序数 $\alpha$ に対する $2^{\aleph_\alpha} = \aleph_{\alpha + 1}$。
:::

::: lean def:cof-gch
:::

@prop:crd-continuum により、$2^{\aleph_0}$ は $\mathbb{R}$ の枢機卿になります。実数のセットのサイズは最大 $2^{\aleph_0}$ です。したがって、$\mathsf{CH}$ では、実数の各セットは数えられるか、サイズが $\aleph_1 = |\mathbb{R}|$ になります。

## ZFC が証明するもの

無限基数 $\kappa$ および $\lambda$ について、ZFC は関数 $\kappa \mapsto 2^\kappa$ に関する 3 つの事実を証明します。

1. $\kappa < 2^\kappa$、カントールの定理による (@prop:cof-cantor-special);
2. $\kappa \le \lambda$の場合は$2^\kappa \le 2^\lambda$。
3. $\operatorname{cf} 2^\kappa > \kappa$、作: @cor:cof-cof-power。

単数形の $\kappa$ については、ZFC が $2^\kappa$ についてさらに証明するため、そのケースは扱いません。ゲーデルは、ZFC が [@godel1938] に一貫性がある場合、ZFC は $\mathsf{CH}$ を反論しないことを示しました。コーエン氏は、ZFCが$\mathsf{CH}$ [@cohen1963]を証明しないことを強引に示した。 F9 はそのようなモデルを強制法的に構築します。常連の枢機卿については、事実 2 と 3 が ZFC が証明するすべてであることをイーストンは示しました。

::: remark rem:cof-easton (イーストンの定理)
$F$ を、2 つのプロパティを持つ、通常の基数から基数までの式で与えられる関数とします: if $\kappa \le \lambda$、then $F(\kappa) \le F(\lambda)$、および $\operatorname{cf} F(\kappa) > \kappa$。 ZFC が一貫している場合、ZFC には通常の $\kappa$ ごとに $2^\kappa = F(\kappa)$ が含まれるモデルがあります。 Easton は [@easton1970] を強制法することでこれを証明しました。定理を述べるだけであり、証明するものではありません。
:::

$\kappa = \aleph_0$ の場合、イーストンの定理によれば、$2^{\aleph_0}$ は不可算の共終性の基数になり得るとされています。したがって、$\aleph_1$、$\aleph_2$、$\aleph_{\omega + 1}$、または $\aleph_{\omega_1}$ は可能ですが、$\aleph_\omega$ は可能ではありません。 @fig:cof-continuum-options は ZFC が許可するアレフを示し、@fig:cof-easton は Easton の条件を満たす関数を示します。

::: figure fig:cof-continuum-options {fig=f3-cof-continuum-options width=0.9}
ZFC が $2^{\aleph_0}$ に許可する値。 $\aleph_\omega$ や $\aleph_{\omega \cdot 2}$ など、共同ファイナリティ $\omega$ のアレフは、@cor:cof-cof-power によって打ち消されます。 $\aleph_1$ 以降の各アレフは、ZFC の一部のモデルにおける $2^{\aleph_0}$ の値です。
:::

::: figure fig:cof-easton {fig=f3-cof-easton width=0.55}
Easton の条件を満たす通常の基数 $\aleph_0, \dots, \aleph_4$ の関数: $2^{\aleph_0} = 2^{\aleph_1} = \aleph_2$、$2^{\aleph_2} = 2^{\aleph_3} = \aleph_5$、および $2^{\aleph_4} = \aleph_7$。値が減少することはなく、それぞれが $\kappa$ より上の後継アレフであるため、その共終性は $\kappa$ より上になります。破線は $\kappa^+$、最小値です。
:::

::: check chk:cof-continuum
1. $\mathsf{GCH}$ は $\mathsf{CH}$ を意味しますか?
2. Easton の条件を満たすのはどれですか: $n$ ごとに $F(\aleph_n) = \aleph_{n + 2}$。 $F(\aleph_0) = \aleph_5$と$F(\aleph_1) = \aleph_3$?
3. $\mathsf{GCH}$ の下の $2^{\aleph_\omega}$ とは何ですか?
:::
