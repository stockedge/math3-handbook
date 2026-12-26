---
title: 共終性、通常の基数、ケーニッヒの定理
---

一部の無限枢機卿には下からの短い経路がありますが、そうでないものもあります。基数 $\aleph_\omega$ は $\aleph_0, \aleph_1, \aleph_2, \dots$ の制限であるため、長さ $\omega$ のシーケンスはそれに達します。 $\omega$ の長さのシーケンスは $\aleph_1$ または $\aleph_{\omega_1}$ に達しません。このようなパスの最小の長さは、コフィナリティです。これは、無限の基数を、短いパスでは到達できない通常の基数と、特異な基数に分割します。 @fig:cof-opening は 2 つのパスを示しています。

::: figure fig:cof-opening {fig=f3-cof-opening width=0.8}
アレフを登る2つの道。一番上の行では、$\omega$ ステップ $\aleph_0, \aleph_1, \aleph_2, \dots$ が $\aleph_\omega$ に達するため、$\operatorname{cf} \aleph_\omega = \omega$ になります。一番下の行では、ステップは $\aleph_\omega$ と $\aleph_{\omega+1}$ を通過し、$\aleph_{\omega_1}$ に到達するには $\omega_1$ ステップが必要です。
:::

共同ファイナリティは枢機卿の権限を制御します。ケーニッヒの定理によれば、基数の合計は、より大きな基数の積よりも小さくなります。 $\kappa < \kappa^{\operatorname{cf} \kappa}$ となり、$2^{\aleph_0} \ne \aleph_\omega$ となります。これが、ZFC が連続体のサイズについて証明したほぼすべてです。ゲーデル、コーエン、イーストンは、他の値が一貫していることを示しました。この章は、一般化連続体仮説、ハウスドルフの公式、および Mathlib ステートメントの下でのべき乗 $\kappa^\lambda$ で終わります。

## 目標

この章を終えると、次のことができるようになります。

- 順序数の共終性、および $\varepsilon_0$ より下の各順序数と @alg:cof-ordinal の共終性を計算します。
- $\operatorname{cf} \operatorname{cf} \alpha = \operatorname{cf} \alpha$、各後継基数が正規であること、および制限 $\alpha$ に対する $\operatorname{cf} \aleph_\alpha = \operatorname{cf} \alpha$ を証明します。
- ケーニッヒの定理を対角論法で証明し、@alg:cof-konig-finite を使用して有限族の対角点を計算します。
- $\kappa < \kappa^{\operatorname{cf} \kappa}$ と $\operatorname{cf} 2^\kappa > \kappa$ を証明し、$2^{\aleph_0} \ne \aleph_\omega$ を推測します。
- $\mathsf{CH}$、$\mathsf{GCH}$、イーストンの定理を述べ、$2^\kappa$ について ZFC が証明したことを述べます。
- $\mathsf{GCH}$ の下で $\kappa^\lambda$ を計算し、ハウスドルフの公式を使用します。
- Mathlib ステートメント `Ordinal.cof`、`Cardinal.IsRegular`、`Cardinal.sum_lt_prod`、および `Cardinal.lt_power_cof_ord` を読み取ります。

## 前提条件

第 3 章の順序数、後続関数、極限値 (@def:wo-ordinal、@def:wo-successor、@def:wo-limit)、および第 5 章の正規形 (@thm:oar-cantor-normal-form) が必要です。アレフ、基数の和、積、べき乗、および第 6 章の和集合 (@def:crd-aleph、@def:crd-family-sum、@def:crd-power、@thm:crd-union-bound、@thm:crd-hessenberg) が必要です。セクション 8.2 以降では、第 7 章 (@cor:cho-cardinal) と同様に、選択公理を使用します。
