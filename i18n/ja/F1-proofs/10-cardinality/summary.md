---
title: 概要
---

- 2 つのセットの間に全単射がある場合 (@def:equinumerous)、2 つのセットは等数 $A \approx B$ になります。関係 $\approx$ は帰納的、対称的、推移的です (@prop:card-equinumerous-equivalence)。無限集合は、$\mathbb{N}$ が偶数であるように、また、開業時のホテルが移転後の客室に相当するように、それ自体の適切な部分集合と等価になる可能性があります。
- 集合は、ある $\{1, \dots, n\}$ (@def:finite-set) と同数のときに有限です。 $\{1, \dots, n + 1\}$ から $\{1, \dots, n\}$ (@thm:no-injection-succ) への注入はないため、要素の数 $\lvert A \rvert$ は明確に定義され、鳩の巣原理が成り立ちます (@cor:card-pigeonhole)。有限セットは適切なサブセットと等価ではなく、$\mathbb{N}$ が注入されるセットは無限です。
- 集合は、有限であるか、$\mathbb{N}$ (@def:countable) と等数である場合に可算です。空ではないセットの場合、これは、$\mathbb{N}$ への注入があるときと、$\mathbb{N}$ (@prop:countable-iff-injection) からの全射があるときに正確に当てはまります。可算セットのサブセットとイメージは可算です。
- カントールのペア $\pi(m, n) = T(m + n) + n$ は全単射 $\mathbb{N} \times \mathbb{N} \to \mathbb{N}$ (@prop:card-pairing) であり、@alg:pairing はそれとその逆を計算します。セット $\mathbb{Z}$ および $\mathbb{Q}$ は可算 (@thm:rationals-countable) で、Calkin-Wilf ツリーには繰り返しのない正の有理数がリストされます (@prop:card-calkin-wilf)。
- 有限積、可算和集合、および可算集合の有限リストは可算です (@prop:card-product-countable、@prop:card-countable-union、@prop:card-finite-sequences)。可算和集合の証明には可算選択を使用します。
- セットは、数えられない場合には数えられません (@def:uncountable)。対角線の引数は、0 と 1 のシーケンスの集合 $\{0, 1\}^{\mathbb{N}}$ が不可算 (@thm:cantor-diagonal) であることを証明します。インジケーター $\chi_S$ の場合、$\mathcal{P}(\mathbb{N})$、$\mathbb{R}$ も同様です。
- 関数なし $A \to \mathcal{P}(A)$ は全射 (@thm:cantor-power-set) なので、各セットの $A \prec \mathcal{P}(A)$ $A$ (@cor:card-power-larger) となり、最大サイズはありません。その証明は、ラッセルのパラドックスが定理になったことです。
- $A \preceq B$ と $B \preceq A$ の場合、$A \approx B$ (@thm:schroeder-bernstein)。多くの場合、両方向の注入は全単射よりも見つけやすいです。たとえば、$[0, 1] \approx (0, 1)$ や $\mathbb{R} \approx \mathcal{P}(\mathbb{N})$ などです。
- $\mathbb{N}$のサイズは$\aleph_0$です。厳密にサイズが $\mathbb{N}$ と $\mathbb{R}$ の間にある集合は存在しないという連続体仮説は、通常の集合の公理からは証明も反駁もできません。選択公理により、任意の 2 つのセットが比較可能になります。
- Lean では、全単射は同値 `α ≃ β`、つまりその逆関数をもつ関数です。 Mathlib には `Countable`、`Nat.pair`、`Function.cantor_surjective`、`Function.Embedding.schroeder_bernstein` があり、対角論とカントールの定理はそれぞれ数行かかります。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $A \approx B$ | $A$ は $B$ と等価です。$A$ から $B$ への全単射があります。 @sec:same-size |
| $\lvert A \rvert$ |有限集合の要素の数 $A$ | |
| $\chi_S$ |サブセット $S$ のインジケーター関数。$S$ では値 1、$S$ では値 0 になります。 |
| $A \preceq B$ | $A$ は最大でも $B$ と同じ大きさです。$A$ から $B$ への注入があります。 @sec:cantor-theorem |
| $A \prec B$ | $A$ は $B$ より小さい: $A \preceq B$ および $A$ は $B$ と等価ではありません | @sec:cantor-theorem |
| $\aleph_0$ | aleph ゼロ、$\mathbb{N}$ および各可算無限集合のサイズ | |
