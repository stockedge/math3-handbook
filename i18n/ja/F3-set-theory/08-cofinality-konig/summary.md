---
title: 概要
---

- 順序数 $\alpha$ のサブセットは、そのすべての上に $\alpha$ の要素がない場合 (@def:cof-cofinal)、共終になります。 cofinality $\operatorname{cf} \alpha$ は、cofinal サブセット (@def:cof-cofinality) の最小次数タイプです。枢機卿、$\operatorname{cf} \operatorname{cf} \alpha = \operatorname{cf} \alpha$(@prop:cof-cof-cof)です。
- $\varepsilon_0$ より下では、共終点は $0$、$1$、または $\omega$ であり、@alg:cof-ordinal は正規形式からの共終点シーケンスを使用して計算します。
- 無限基数は、それ自体が共終性である場合は正則であり、それ以外の場合は単数です (@def:cof-regular、@def:cof-singular)。選択により、各後継枢機卿は正規 (@thm:cof-successor-regular) になります。制限 $\alpha$、$\operatorname{cf} \aleph_\alpha = \operatorname{cf} \alpha$ の場合、$\aleph_\omega$ は単数 (@prop:cof-aleph-omega) です。
- ケーニッヒの定理: 各 $i$ が $\kappa_i < \lambda_i$ の場合、$\sum_i \kappa_i < \prod_i \lambda_i$ (@thm:cof-konig)。証明は対角引数であり、@alg:cof-konig-finite は有限ファミリの対角点を計算します。カントールの定理は特殊な場合 (@prop:cof-cantor-special) です。
- 無限の $\kappa$、$\kappa < \kappa^{\operatorname{cf} \kappa}$ (@thm:cof-power-cof)、および $\operatorname{cf} 2^\kappa > \kappa$ (@cor:cof-cof-power) ごとに。つまり、$2^{\aleph_0} \ne \aleph_\omega$（@cor:cof-continuum-not-aleph-omega）です。
- 無限の $\kappa$ (@def:cof-ch、@def:cof-gch) ごとに、$\mathsf{CH}$ は $2^{\aleph_0} = \aleph_1$ と言い、$\mathsf{GCH}$ は $2^\kappa = \kappa^+$ と言います。 ZFC に一貫性がある場合、ZFC は $\mathsf{CH}$ を証明も反駁もしません。イーストンの定理により、通常の $\kappa$ の場合、$2^\kappa$ は $\operatorname{cf} 2^\kappa > \kappa$ (@rem:cof-easton) を伴う任意の非減少関数になります。
- 強力な制限基数は、より小さい $\lambda$ (@def:cof-strong-limit) ごとに $2^\lambda$ を超えます。 $\mathsf{GCH}$ では、$\operatorname{cf} \kappa$ の決定に従って、$\kappa^\lambda$ は $\kappa$、$\kappa^+$、または $\lambda^+$ になります (@prop:cof-gch-powers)。ハウスドルフの公式 $\aleph_{\alpha + 1}^{\aleph_\beta} = \aleph_{\alpha + 1} \cdot \aleph_\alpha^{\aleph_\beta}$ は ZFC (@thm:cof-hausdorff) に当てはまります。
- Mathlib では、`Ordinal.cof`、`Cardinal.IsRegular`、`isRegular_succ`、`sum_lt_prod`、および `lt_power_cof_ord` にこの章の結果が記載されており、$2^{\aleph_0} \ne \aleph_\omega$ には 5 行かかります。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\operatorname{cf} \alpha$ | $\alpha$ の共終性 | |
| $\mathsf{CH}$ |連続体仮説 | @sec:cof-continuum |
| $\mathsf{GCH}$ |一般化された連続体仮説 | @sec:cof-continuum |
