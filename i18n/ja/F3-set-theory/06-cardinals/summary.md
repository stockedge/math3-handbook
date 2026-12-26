---
title: 概要
---

- 初期順順序数は、より小さい順順序数と等数ではない順順序数であり、基数は初期順順序数 (@def:crd-initial-ordinal、@def:crd-cardinal) です。順序が整ったセット $A$ の場合、$|A|$ は $A$ の最小順序と等価であり、$A \preceq B$ (@prop:crd-compare) の場合は $|A| \le |B|$ になります。
- ハートグスの定理は、各セット $A$ に対して、選択の余地なく、$A$ に注入されない最小順序 $h(A)$ を与えます (@thm:crd-hartogs)。後継枢機卿は$\kappa^+ = h(\kappa)$。
- アレフは$\omega_0 = \omega$、$\omega_{\alpha + 1} = \omega_\alpha^+$、$\omega_\lambda = \sup_{\alpha < \lambda} \omega_\alpha$(@def:crd-aleph)です。各無限基数を順番に 1 回ずつリストします (@prop:crd-alephs)。順序数 $\omega_1$ は、可算順序数のセットです。
- 基数の和と積は、素和集合と積 (@def:crd-sum、@def:crd-product) のサイズです。これらは可換性および結合性があり、乗算は加算よりも分配されます (@prop:crd-laws)。カントールのペアリング機能では$\aleph_0 \cdot \aleph_0 = \aleph_0$(@alg:crd-cantor-pairing)と表示されます。
- 正規順序では、順序数のペアがシェルごとにリストされます (@def:crd-canonical-order、@prop:crd-canonical-order、@alg:crd-canonical-order)。 $\omega_\alpha \times \omega_\alpha$ では、タイプ $\omega_\alpha$ があるため、無限の $\kappa$ (@thm:crd-hessenberg) ごとに $\kappa \cdot \kappa = \kappa$ になります。したがって、一方が無限で両方が非ゼロの場合は $\kappa + \lambda = \kappa \cdot \lambda = \max(\kappa, \lambda)$ (@prop:crd-max) となります。
- パワー $\kappa^\lambda$ は、$\lambda$ から $\kappa$ (@def:crd-power) までの関数セットのサイズです。 $\kappa^{\lambda + \mu} = \kappa^\lambda \cdot \kappa^\mu$、$(\kappa^\lambda)^\mu = \kappa^{\lambda \cdot \mu}$(@prop:crd-power-laws)を満たします。 $|\mathcal{P}(A)| = 2^{|A|}$、および$\kappa < 2^\kappa$。
- $|\mathbb{R}| = 2^{\aleph_0} = \aleph_0^{\aleph_0} = \mathfrak{c}$、$|\mathbb{R}^n| = \mathfrak{c}$（@prop:crd-continuum）。
- 最大 $\kappa$ のサイズの $|I|$ セットの結合は、最大 $|I| \cdot \kappa$ のサイズになります。証明では、各セットの列挙 (@thm:crd-union-bound) が選択されます。基本的な $\aleph_\omega$ は、数えられるほど多くの小さなセットの結合です。
- ベス番号は、$\beth_0 = \aleph_0$、$\beth_{\alpha + 1} = 2^{\beth_\alpha}$、および限界値の最高値 (@def:crd-beth) です。 $|C(\mathbb{R})| = \beth_1$、$|\mathbb{R}^{\mathbb{R}}| = |\mathcal{P}(\mathbb{R})| = \beth_2$(@prop:crd-continuous-functions)。
- Mathlib では、`Cardinal.mk`、`Cardinal.mul_eq_self`、`Cardinal.add_eq_max`、`Cardinal.cantor`、`Cardinal.aleph`、`Cardinal.beth`、`Cardinal.power_def`、`Cardinal.mk_real` がこの章の事実を述べています。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\lvert A \rvert$ |集合 $A$ の基数、$A$ と同数の最小順序数 | |
| $\omega_\alpha$ |インデックス $\alpha$ を持つ最初の順序数、順序数としての $\alpha$ 番目の無限基数 | |
| $\aleph_\alpha$ | aleph $\alpha$、インデックス $\alpha$ を持つ無限基数 | |
| $h(A)$ | $A$ のハートグス数、$A$ に注入されない最小順順序数 | |
| $\kappa^{+}$ | $\kappa$ の後継枢機卿、$\kappa$ より大きい最小枢機卿 | |
| $\mathfrak{c}$ |連続体の基数、2 からアレフ ゼロ | @sec:crd-exponentiation |
| $\beth_\alpha$ | beth $\alpha$、インデックス $\alpha$ の beth 番号 | |
