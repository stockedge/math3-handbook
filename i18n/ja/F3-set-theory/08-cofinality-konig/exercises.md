---
title: 演習
---

::: exercise exr:cof-small-ordinals {level=1}
各順序数の共終性を見つけます: $0$、$7$、$\omega + 3$、$\omega \cdot 2$、$\omega^2$、$\omega^\omega + \omega$、$\omega_1 + \omega$、および $\omega_1 \cdot 2$。
:::

::: exercise exr:cof-which-regular {level=1}
これらの基数のうちどれが正規であるかを述べ、それぞれの共同終局性を示します: $\aleph_0$、$\aleph_5$、$\aleph_\omega$、$\aleph_{\omega + 1}$、$\aleph_{\omega \cdot 2}$、$\aleph_{\omega_1}$、$\aleph_{\omega_1 + 1}$。
:::

::: exercise exr:cof-cofinal-subsets {level=1}
$\omega + \omega$ の次のサブセットは、偶数のセットである $\{\omega\}$、$\{\omega + n^2 : n < \omega\}$、$\{\omega + 1\}$、および $(\omega + \omega) \setminus \omega$ のどれですか?
:::

::: exercise exr:cof-finite-sums {level=1}
1. $\kappa = (1, 2, 3)$ と $\lambda = (2, 3, 4)$、および $\kappa = (0, 0, 0)$ と $\lambda = (1, 1, 1)$ の $\sum_i \kappa_i$ と $\prod_i \lambda_i$ を計算します。
2. $\kappa = \lambda = (2, 2)$ については、$\sum_i \kappa_i$ と $\prod_i \lambda_i$ を比較します。
3. $\kappa_n = \lambda_n = 1$ と $n < \omega$ については、$\sum_n \kappa_n$ と $\prod_n \lambda_n$ を比較します。パート 2 とパート 3 でケーニッヒの定理のどの仮説が失敗しますか?
:::

::: exercise exr:cof-cof-cof {level=2}
@prop:cof-cof-cof のパート 2: $\operatorname{cf} \operatorname{cf} \alpha = \operatorname{cf} \alpha$ を証明します。 $\operatorname{cf} \alpha$ から $\alpha$ までの厳密に増加する共最終マップを、$\operatorname{cf} \operatorname{cf} \alpha$ から $\operatorname{cf} \alpha$ までのマップと組み合わせて構成します。
:::

::: exercise exr:cof-aleph-indices {level=2}
$\operatorname{cf} \omega_{\omega + \omega}$、$\operatorname{cf} \omega_{\omega_1}$、$\operatorname{cf} \omega_{\omega_\omega}$、$\operatorname{cf} \omega_{\omega_1 + 1}$ を見つけます。
:::

::: exercise exr:cof-konig-finite {level=2}
自然数の有限族に対するケーニッヒの定理を、添字の数に関する帰納法によって証明します。$i < n$ に対して $\kappa_i < \lambda_i$ の場合は、$\sum_{i < n} \kappa_i < \prod_{i < n} \lambda_i$ になります。
:::

::: exercise exr:cof-omega1-omega {level=2}
$\operatorname{cf} (\omega_1 \cdot \omega)$ と $\operatorname{cf} (\omega \cdot \omega_1)$ を見つけます。まず各製品を最高値として書きます。
:::

::: exercise exr:cof-compute {level=2 compute=true}
1. @alg:cof-ordinal の `Cof` および `Seq` を使用して、$\omega^2 \cdot 3$、$\omega^3 + \omega$、$\omega^5$、および $\omega^\omega$ の共終結性と項 $\alpha[0], \dots, \alpha[3]$ を見つけます。
2. 順順序数 $0 < \alpha < \omega^\omega$ が、正規形の最後の項が正の指数を持つ場合に、まさに共終性 $\omega$ を持つことを証明します。
:::

::: exercise exr:cof-strong-limits {level=2}
1. $\aleph_1$ が強力な制限基数ではないことを示します。
2. $\beth_\omega$ が特異な強い制限基数であることを示します。
3. $\mathsf{GCH}$ の下では、$\aleph_\omega$ が強力な制限基数であることを示します。
:::

::: exercise exr:cof-successor-countable {level=3}
$\aleph_1$ が選択公理の代わりに可算選択をもつ正則であることを証明します。 @prop:cho-countable-union を使用して、証明によって無限に多くの選択が行われる場所を言います。
:::

::: exercise exr:cof-aleph-omega-power {level=3}
1. $\sum_{n < \omega} \aleph_n = \aleph_\omega$ を表示します。
2. ケーニッヒの定理を $\kappa_n = \aleph_n < \lambda_n = \aleph_{n + 1}$ に適用し、$\aleph_\omega < \aleph_\omega^{\aleph_0}$ を導き出します。
3. この証明を @thm:cof-power-cof の証明と比較してください。
:::

::: exercise exr:cof-continuum-values {level=3}
$2^{\aleph_0} \ne \aleph_{\omega + \omega}$ を証明してください。次に、この章の結果で $2^{\aleph_0} \ne \aleph_\alpha$ が証明される各順序数 $\alpha$ を見つけます。
:::

::: exercise exr:cof-hausdorff-powers {level=3}
1. @thm:cof-hausdorff を使用して、各 $n < \omega$ の $\aleph_n^{\aleph_0} = \aleph_n \cdot 2^{\aleph_0}$ を証明します。
2. $\aleph_n \le 2^{\aleph_0}$ のときは $\aleph_n^{\aleph_0} = 2^{\aleph_0}$ であると推測します。
3. $\mathsf{GCH}$ の下で、パート 1 を @prop:cof-gch-powers と照合します。
:::

::: exercise exr:cof-two-to-aleph-omega {level=3}
$\operatorname{cf} 2^{\aleph_\omega} > \aleph_\omega$ を証明してください。 $2^{\aleph_\omega} \ne \aleph_{\omega \cdot 2}$ と $2^{\aleph_\omega} \ne \aleph_{\omega_1}$ を推測します。
:::

::: exercise exr:cof-konig-paper {level=4 source=konig1905}
1904 年の会議で、ケーニッヒは @thm:cof-konig のより弱い形式、つまり $\kappa_0 < \kappa_1 < \kappa_2 < \dots$ が非ゼロ基数の場合は $\sum_n \kappa_n < \prod_n \kappa_n$ であると述べました。 @thm:cof-konig からこの形式を派生させ、証明に $\kappa_0 \ne 0$ が必要な場所を言います。 $\aleph_\omega < \aleph_\omega^{\aleph_0}$ を証明するために使用します。次に、1905 年のケーニッヒの論文を読み、その議論を @thm:cof-konig の証明と比較します。
:::

::: exercise exr:cof-hausdorff-paper {level=4 source=hausdorff1908}
ハウスドルフは、順順序数だけでなく、線形順序の共終性を研究しました。線形次数 $L$ の場合、$\operatorname{cf} L$ を $L$ の整った順序の余終部分集合の最小次数型とします。

1. それぞれの線形次数が適切に順序付けられた余終部分集合を持つことを選択して証明します。
2. $\operatorname{cf} L$ が $0$、$1$、または通常の基数であることを証明します。
3. $\operatorname{cf} \mathbb{Q}$、$\operatorname{cf} \mathbb{R}$、および $\mathbb{Q}$ の後に $\omega_1$ が続く順序の同時終結性を求めます。
:::

::: exercise exr:cof-easton-paper {level=4 source=easton1970}
1. 関数 $\kappa \mapsto 2^\kappa$ が @rem:cof-easton の 2 つの条件を満たすことを ZFC で証明します。
2. $2^{\aleph_0}$ と $2^{\aleph_1}$ のどちらの選択肢が両方の条件を満たしますか: $(\aleph_2, \aleph_2)$。 $(\aleph_3, \aleph_2)$; $(\aleph_{\omega_1}, \aleph_{\omega_1})$; $(\aleph_{\omega_1}, \aleph_{\omega_1 + 1})$?
:::
