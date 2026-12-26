---
title: 概要
---

- モノイド カテゴリには、積 $\otimes$、単位 $I$、および五角形と三角形の同型写像 $\alpha$、$\lambda$、$\rho$ があります。例としては、リプレゼンテーション (@def:mnct-rep) と段階的空間 (@def:mnct-graded) があります。線形モノイダル圏には、射 (@def:mnct-linear) に関する双線形 $\otimes$ があります。
- 関手 $I \otimes -$ および $- \otimes I$ は忠実です (@lem:mnct-cancel)。したがって、$\lambda_{A \otimes B} \circ \alpha_{I, A, B} = \lambda_A \otimes 1_B$、その鏡像、および $\lambda_I = \rho_I$ は公理 (@thm:mnct-kelly) から導き出されます。 2 つのユニットは、$\lambda$ (@prop:mnct-unit-unique) を尊重する 1 つのマップによって同形です。
- 交換則を満たす単位を持つ 2 つの積は、等しく、可換かつ結合的です (@thm:mnct-eckmann-hilton)。したがって、スカラー $\operatorname{End}(I)$ は通勤します (@cor:mnct-scalars)。これらは両側から射に作用し、2 つの作用は異なる場合があります (@prop:mnct-two-actions)。
- Lax、oplax (@def:mnct-oplax) および強いモノイド関手は、一方向の写像、他の方向の写像、または同型写像によって積を保持します。複合材料は同じタイプ (@prop:mnct-compose) で、$\operatorname{Hom}(I, -)$ は緩い (@prop:mnct-points) です。モノイド自然変換はこれらのマップ (@def:mnct-monoidal-transformation) を尊重します。
- $L \dashv R$ の場合、$L$ の oplax 構造は、$R$ (@thm:mnct-adjoint) の lax 構造に対応します。モノイド等価の随伴擬似逆行列には、適合する強力なモノイド構造が 1 つだけあります (@thm:mnct-equivalence)。モノイド構造は等価関係 (@prop:mnct-transport) に沿って移動できます。
- $G$ グレーディング空間上のスカラー $\omega(a, b, c)$ は、$\omega$ が 3-cocycle の場合にアソシエーターを正確に提供し、$\omega$ が正規化されている場合 (@thm:mnct-vec-omega)、通常の単位マップが正確に適合します。プロダクト マップは、共有境界 (@prop:mnct-coboundary) を正確に削除できます。
- $\mathbb{Z}/2$ の場合、符号 $\omega(1, 1, 1) = -1$ は共循環であり、$-1 \neq 1$ (@prop:mnct-z2) の場合は共境界はありません。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $I$ |モノイダル圏の単位オブジェクト | @sec:mnct-examples |
| $A \otimes B$ | 2 つのオブジェクトまたはモノイダル圏の 2 つの射の積 | @sec:mnct-examples |
| $\alpha_{A, B, C}$ |アソシエータ、$(A \otimes B) \otimes C$ から $A \otimes (B \otimes C)$ | |
| $\lambda_A$ |左側のユニット マップ、$I \otimes A$ から $A$ | |
| $\rho_A$ |正しい単位マップ、$A \otimes I$ から $A$ | |
| $\operatorname{Rep}_K(G)$ | $K$ 上の $G$ の有限次元表現の圏 | |
| $\mathsf{Vect}_K(G)$ | $K$ 上の $G$ 段階ベクトル空間のカテゴリ | |
| $K_a$ |次数 $a$ の段階空間としてのフィールド $K$ | |
| $\operatorname{End}(I)$ |単位オブジェクトの準同型、モノイダル圏のスカラー | @sec:mnct-scalars |
| $\varphi_{A, B}$ |緩いモノイド関手のマップ $F(A) \otimes F(B) \to F(A \otimes B)$ | |
| $\psi_{A, B}$ | oplax モノイダル関手の写像 $F(A \otimes B) \to F(A) \otimes F(B)$ | |
| $\omega(a, b, c)$ | 3 共サイクル $\omega$ の値、$K$ の非ゼロ要素 | |
| $\partial \beta$ | $G^2$ から $K^\times$ へのマップ $\beta$ の境界 | |
| $\mathsf{Vect}_K(G, \omega)$ |アソシエーター $\alpha^\omega$ を使用した $G$ グレーディング スペース | |
