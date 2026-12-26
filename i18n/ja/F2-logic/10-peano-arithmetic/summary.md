---
title: 概要
---

- ペアノ システムの帰納公理はすべての部分集合について述べています。一次論理は、式が定義する集合に対してのみ帰納法を述べることができ、式ごとに 1 つの公理 (@def:pa-induction-schema) が含まれます。
- ロビンソン算術 $\mathsf{Q}$ には、$0$、$S$、$+$、$\cdot$、$<$ (@def:pa-robinson) の 8 つの公理があります。数値(@prop:pa-numerals)で計算しますが、$x + y = y + x$(@prop:pa-q-not-commutative)などの一般法則を証明するものではありません。
- ペアノ算術 $\mathsf{PA}$ は、帰納スキーマ (@def:pa-peano-arithmetic) を使用した $\mathsf{Q}$ です。これは、算術と順序の法則、最小数の原則と余りによる除算 (@prop:pa-add-commutative、@prop:pa-order、@prop:pa-least-number、@prop:pa-division) を証明します。
- $\mathsf{Q}$ は、各有界文 (@prop:pa-delta-zero-absolute) を決定し、それぞれの真の $\Sigma_1$ 文を証明します。限定検索は、限定された式 (@alg:pa-delta-zero) の真偽を計算します。
- $\mathfrak{N}$ で true となる文の各セットには、可算非標準モデル (@thm:pa-nonstandard-exists) があります。その標準部品は初期セグメント (@prop:pa-standard-initial) であり、その注文タイプは $\mathbb{N} + \mathbb{Q} \times \mathbb{Z}$ (@thm:pa-order-type) です。
- オーバースピル: 各標準要素で真となる式は、非標準要素でも真になります (@thm:pa-overspill)。したがって、標準部分は定義できず (@prop:pa-standard-not-definable)、各標準番号で割り切れる非標準要素が存在します (@prop:pa-divisible-element)。
- プレスバーガー算術、つまり乗算を伴わない加算の理論は完全であり、決定可能です (@thm:pa-presburger-complete)。乗算は加算から定義できません (@prop:pa-mul-not-definable)。
- グッドスタインの定理とパリス・ハリントンの定理は、$\mathfrak{N}$ では真ですが、$\mathsf{PA}$ (@thm:pa-goodstein) では証明できません。 $\mathsf{PA}$ の非標準モデルには計算可能な演算 (@thm:pa-tennenbaum) はありません。
